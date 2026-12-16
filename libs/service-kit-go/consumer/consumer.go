// Package consumer consome eventos do Kafka com a regra do ADR 0078:
// inbox para ignorar repetidos, três tentativas e depois a DLQ.
//
//	evento ──▶ BEGIN
//	           INSERT INTO inbox(event_id) … ON CONFLICT DO NOTHING
//	           já existia? ──sim──▶ ROLLBACK, confirma ao Kafka
//	                │não
//	           handler (o caso de uso entra na mesma transação)
//	           COMMIT ──▶ confirma ao Kafka
//
//	falhou? ──▶ erro de domínio ou evento que não decodifica ──▶ DLQ direto
//	        └─▶ outro erro ──▶ tenta de novo em 1 s, 5 s e 30 s ──▶ DLQ
//
// A DLQ é o tópico doni.dlq.<serviço>, com a mensagem original e headers
// doni_dlq_* dizendo de onde veio e por que falhou.
//
// O serviço só escreve o handler, em entrypoints/kafka:
//
//	c, err := consumer.New(consumer.Options{
//		Service: "notification",
//		Brokers: cfg.KafkaBrokers,
//		Topics:  []string{"doni.identity.v1"},
//		Pool:    pool,
//		Logger:  logger,
//		Handlers: map[string]consumer.Handler{
//			"doni.identity.v1.UserRegistered": func(ctx context.Context, m consumer.Message) error {
//				var e identityv1.UserRegistered
//				if err := consumer.Decode(m, &e); err != nil {
//					return err
//				}
//				_, err := welcome.Execute(ctx, command.SendWelcomeInput{UserID: e.GetUserId()})
//				return err
//			},
//		},
//	})
//	go c.Run(ctx)
//
// Os eventos de todas as partições são processados um de cada vez. Um tipo
// sem handler é ignorado (o tópico tem outros eventos do contexto).
package consumer

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
	"github.com/doni-app/doni/libs/service-kit-go/health"
	"github.com/doni-app/doni/libs/service-kit-go/postgres"
)

// InboxSchema é o CREATE TABLE da inbox. Inclua no esquema do serviço.
//
//go:embed inbox.sql
var InboxSchema string

// DefaultBackoff são as esperas entre as tentativas (ADR 0078).
var DefaultBackoff = []time.Duration{time.Second, 5 * time.Second, 30 * time.Second}

// Message é um evento recebido, com o envelope CloudEvents (ADR 0009).
type Message struct {
	ID      uuid.UUID // ce_id
	Type    string    // ce_type: nome completo da mensagem no .proto
	Source  string    // ce_source: o serviço que publicou
	Time    time.Time // ce_time
	Topic   string
	Key     []byte // id do agregado
	Payload []byte // o evento em Protobuf
}

// Handler trata um tipo de evento. Rode o caso de uso com o ctx recebido:
// ele carrega a transação da inbox.
type Handler func(ctx context.Context, m Message) error

// Decode lê o payload. Se não decodifica, tentar de novo não adianta: o
// erro é permanente e o evento vai direto para a DLQ.
func Decode(m Message, into proto.Message) error {
	if err := proto.Unmarshal(m.Payload, into); err != nil {
		return Permanent(fmt.Errorf("decode %s: %w", m.Type, err))
	}
	return nil
}

// Permanent marca um erro que não melhora com novas tentativas.
// Erros de domínio (domainerr) já são tratados como permanentes.
func Permanent(err error) error { return &permanentError{err: err} }

type permanentError struct{ err error }

func (e *permanentError) Error() string { return e.err.Error() }
func (e *permanentError) Unwrap() error { return e.err }

// IsPermanent diz se o erro vai direto para a DLQ, sem novas tentativas:
// marcado com Permanent ou erro de domínio. Útil nos testes dos handlers.
func IsPermanent(err error) bool {
	var p *permanentError
	if errors.As(err, &p) {
		return true
	}
	_, isDomain := domainerr.As(err)
	return isDomain
}

// Options configura o consumidor.
type Options struct {
	// Service é o grupo de consumo e dá o nome da DLQ: doni.dlq.<Service>.
	Service  string
	Brokers  []string
	Topics   []string
	Handlers map[string]Handler
	Pool     *pgxpool.Pool
	Logger   *slog.Logger
	// Backoff padrão: DefaultBackoff. Uma tentativa a mais que esperas.
	Backoff []time.Duration
	// ClientOptions extras para o franz-go (TLS, SASL).
	ClientOptions []kgo.Opt
}

// Consumer lê os tópicos e chama os handlers.
type Consumer struct {
	opts     Options
	client   *kgo.Client
	tracer   *kotel.Tracer
	tx       *postgres.Transactor
	dlqTopic string
	logger   *slog.Logger
}

// New cria o consumidor. Chame depois do telemetry.Start, para o rastro.
// Um grupo novo começa do início dos tópicos, para não perder eventos.
func New(opts Options) (*Consumer, error) {
	if opts.Service == "" || len(opts.Topics) == 0 || opts.Pool == nil {
		return nil, errors.New("consumer: Service, Topics and Pool are required")
	}
	if opts.Backoff == nil {
		opts.Backoff = DefaultBackoff
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	tracer := kotel.NewTracer(kotel.ConsumerGroup(opts.Service))
	k := kotel.NewKotel(kotel.WithTracer(tracer), kotel.WithMeter(kotel.NewMeter()))
	client, err := kgo.NewClient(append([]kgo.Opt{
		kgo.SeedBrokers(opts.Brokers...),
		kgo.ConsumerGroup(opts.Service),
		kgo.ConsumeTopics(opts.Topics...),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
		kgo.WithHooks(k.Hooks()...),
	}, opts.ClientOptions...)...)
	if err != nil {
		return nil, fmt.Errorf("consumer: create client: %w", err)
	}
	return &Consumer{
		opts:     opts,
		client:   client,
		tracer:   tracer,
		tx:       postgres.NewTransactor(opts.Pool),
		dlqTopic: "doni.dlq." + opts.Service,
		logger:   logger,
	}, nil
}

// Check é a verificação do /readyz: o broker responde.
func (c *Consumer) Check() health.Check {
	return func(ctx context.Context) error { return c.client.Ping(ctx) }
}

// Close sai do grupo e fecha a conexão.
func (c *Consumer) Close() { c.client.Close() }

// Run consome até o ctx acabar (devolve nil) ou até não conseguir mandar
// um evento para a DLQ (devolve o erro: o pod reinicia e o evento volta).
func (c *Consumer) Run(ctx context.Context) error {
	for {
		fetches := c.client.PollRecords(ctx, 100)
		if stopping(ctx) || fetches.IsClientClosed() {
			c.client.AllowRebalance()
			return nil
		}
		fetches.EachError(func(topic string, partition int32, err error) {
			c.logger.WarnContext(ctx, "kafka fetch error",
				slog.String("topic", topic), slog.Int("partition", int(partition)), slog.Any("err", err))
		})
		records := fetches.Records()
		for i, r := range records {
			if err := c.process(ctx, r); err != nil {
				// Confirma só o que terminou; o resto volta depois.
				c.commit(ctx, records[:i])
				c.client.AllowRebalance()
				if stopping(ctx) {
					return nil // desligando: o evento volta para quem assumir a partição
				}
				return err
			}
		}
		c.commit(ctx, records)
		c.client.AllowRebalance()
	}
}

func stopping(ctx context.Context) bool { return ctx.Err() != nil }

func (c *Consumer) commit(ctx context.Context, records []*kgo.Record) {
	if len(records) == 0 {
		return
	}
	// Se falhar, os eventos voltam e a inbox os ignora.
	if err := c.client.CommitRecords(context.WithoutCancel(ctx), records...); err != nil {
		c.logger.WarnContext(ctx, "kafka commit failed", slog.Any("err", err))
	}
}

var errDuplicate = errors.New("duplicate event")

func (c *Consumer) process(ctx context.Context, r *kgo.Record) error {
	// O kotel cria o span "process" filho do traceparent do evento, mas num
	// context derivado do record. O span vem para o ctx do Run, que é o que
	// carrega o cancelamento do desligamento.
	_, span := c.tracer.WithProcessSpan(r)
	defer span.End()
	ctx = trace.ContextWithSpan(ctx, span)

	msg, err := parse(r)
	if err != nil {
		return c.deadLetter(ctx, r, Permanent(err), 1)
	}
	handler, ok := c.opts.Handlers[msg.Type]
	if !ok {
		c.logger.DebugContext(ctx, "event without handler", slog.String("type", msg.Type))
		return nil
	}

	attempt := 1
	for ; ; attempt++ {
		err = c.handleOnce(ctx, msg, handler)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if IsPermanent(err) || attempt > len(c.opts.Backoff) {
			break
		}
		c.logger.WarnContext(ctx, "event handler failed, retrying",
			slog.String("type", msg.Type), slog.String("event_id", msg.ID.String()),
			slog.Int("attempt", attempt), slog.Any("err", err))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.opts.Backoff[attempt-1]):
		}
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, "sent to DLQ")
	return c.deadLetter(ctx, r, err, attempt)
}

// handleOnce roda a inbox e o handler numa transação só.
func (c *Consumer) handleOnce(ctx context.Context, msg Message, handler Handler) error {
	err := c.tx.Do(ctx, func(ctx context.Context) (err error) {
		tag, err := postgres.Conn(ctx, c.opts.Pool).Exec(ctx,
			`INSERT INTO inbox (event_id, topic) VALUES ($1, $2) ON CONFLICT DO NOTHING`, msg.ID, msg.Topic)
		if err != nil {
			return fmt.Errorf("inbox: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return errDuplicate
		}
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("handler panicked: %v", r)
			}
		}()
		return handler(ctx, msg)
	})
	if errors.Is(err, errDuplicate) {
		c.logger.DebugContext(ctx, "duplicate event ignored", slog.String("event_id", msg.ID.String()))
		return nil
	}
	return err
}

func (c *Consumer) deadLetter(ctx context.Context, r *kgo.Record, cause error, attempts int) error {
	reason := cause.Error()
	if de, ok := domainerr.As(cause); ok {
		reason = de.Code
	}
	headers := make([]kgo.RecordHeader, 0, len(r.Headers)+5)
	for _, h := range r.Headers {
		if h.Key != "traceparent" && h.Key != "tracestate" { // o kotel põe o do span atual
			headers = append(headers, h)
		}
	}
	headers = append(headers,
		kgo.RecordHeader{Key: "doni_dlq_topic", Value: []byte(r.Topic)},
		kgo.RecordHeader{Key: "doni_dlq_partition", Value: []byte(strconv.Itoa(int(r.Partition)))},
		kgo.RecordHeader{Key: "doni_dlq_offset", Value: []byte(strconv.FormatInt(r.Offset, 10))},
		kgo.RecordHeader{Key: "doni_dlq_attempts", Value: []byte(strconv.Itoa(attempts))},
		kgo.RecordHeader{Key: "doni_dlq_error", Value: []byte(reason)},
	)
	dlq := &kgo.Record{Topic: c.dlqTopic, Key: r.Key, Value: r.Value, Headers: headers}
	if err := c.client.ProduceSync(ctx, dlq).FirstErr(); err != nil {
		return fmt.Errorf("consumer: send to %s: %w", c.dlqTopic, err)
	}
	// Um alerta avisa quando a DLQ recebe algo (ADR 0078).
	c.logger.ErrorContext(ctx, "event sent to DLQ",
		slog.String("dlq", c.dlqTopic), slog.String("topic", r.Topic),
		slog.Int("partition", int(r.Partition)), slog.Int64("offset", r.Offset),
		slog.Int("attempts", attempts), slog.Any("err", cause))
	return nil
}

func parse(r *kgo.Record) (Message, error) {
	h := map[string]string{}
	for _, header := range r.Headers {
		h[header.Key] = string(header.Value)
	}
	id, err := uuid.Parse(h["ce_id"])
	if err != nil {
		return Message{}, errors.New("missing or invalid ce_id header")
	}
	if h["ce_type"] == "" {
		return Message{}, errors.New("missing ce_type header")
	}
	m := Message{
		ID: id, Type: h["ce_type"], Source: h["ce_source"],
		Topic: r.Topic, Key: r.Key, Payload: r.Value,
	}
	if t := h["ce_time"]; t != "" {
		if m.Time, err = time.Parse(time.RFC3339Nano, t); err != nil {
			return Message{}, errors.New("invalid ce_time header")
		}
	}
	return m, nil
}
