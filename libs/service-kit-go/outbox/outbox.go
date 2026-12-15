// Package outbox grava os eventos de integração na tabela outbox, na mesma
// transação da mudança (ADR 0020). Ninguém publica no Kafka direto; o
// Debezium lê a tabela.
//
// No esquema do serviço (Atlas), inclua Schema. No repositório (ADR 0055):
//
//	events := outbox.New(outbox.Options{Source: "identity", Topic: "doni.identity.v1"})
//
//	return r.tx.Do(ctx, func(ctx context.Context) error {
//		q := postgres.Conn(ctx, r.pool)
//		// … grava o agregado com q …
//		row, err := events.Row(ctx, outbox.Event{Message: msg, AggregateID: user.ID.String(), OccurredAt: now})
//		if err != nil {
//			return err
//		}
//		return outbox.Insert(ctx, q, row)
//	})
package outbox

import (
	"context"
	_ "embed"
	"fmt"
	"time"
	"uuid"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/proto"

	"github.com/doni-app/doni/libs/service-kit-go/postgres"
)

// Schema é o CREATE TABLE da outbox, igual ao do kit TS.
//
//go:embed schema.sql
var Schema string

// Options identificam quem publica.
type Options struct {
	// Source é o serviço: vai no header ce_source.
	Source string
	// Topic é o tópico do contexto: doni.<contexto>.v1 (ADR 0009).
	Topic string
}

// Event é um evento de integração para gravar.
type Event struct {
	// Message é o evento gerado do .proto, como *identityv1.UserRegistered.
	Message proto.Message
	// AggregateID vira a chave da mensagem no Kafka (ordem por agregado).
	// É texto porque o id do usuário é o sub do Zitadel (ADR 0095): passe
	// id.String() ou userID.String().
	AggregateID string
	OccurredAt  time.Time
}

// Row é uma linha da tabela outbox.
type Row struct {
	ID          uuid.UUID
	Topic       string
	AggregateID string
	Type        string
	Source      string
	OccurredAt  time.Time
	Traceparent *string
	Payload     []byte
}

// Outbox monta as linhas de um serviço.
type Outbox struct{ opts Options }

// New cria o Outbox do serviço.
func New(opts Options) *Outbox { return &Outbox{opts: opts} }

// Row monta a linha: id UUIDv7, tipo = nome completo da mensagem no .proto,
// payload em Protobuf e o traceparent do span ativo, para o trace
// atravessar o Kafka (ADR 0031).
func (o *Outbox) Row(ctx context.Context, e Event) (Row, error) {
	payload, err := proto.Marshal(e.Message)
	if err != nil {
		return Row{}, fmt.Errorf("outbox: marshal %T: %w", e.Message, err)
	}
	return Row{
		ID:          uuid.NewV7(),
		Topic:       o.opts.Topic,
		AggregateID: e.AggregateID,
		Type:        string(e.Message.ProtoReflect().Descriptor().FullName()),
		Source:      o.opts.Source,
		OccurredAt:  e.OccurredAt,
		Traceparent: traceparent(ctx),
		Payload:     payload,
	}, nil
}

// Insert grava as linhas. Passe a conexão de postgres.Conn, dentro da
// transação da mudança.
func Insert(ctx context.Context, q postgres.Querier, rows ...Row) error {
	for _, r := range rows {
		_, err := q.Exec(ctx,
			`INSERT INTO outbox (id, topic, aggregate_id, type, source, occurred_at, traceparent, payload)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			r.ID, r.Topic, r.AggregateID, r.Type, r.Source, r.OccurredAt, r.Traceparent, r.Payload)
		if err != nil {
			return fmt.Errorf("outbox: insert %s: %w", r.Type, err)
		}
	}
	return nil
}

func traceparent(ctx context.Context) *string {
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	if tp := carrier.Get("traceparent"); tp != "" {
		return &tp
	}
	return nil
}
