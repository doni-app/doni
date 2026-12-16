package consumer_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
	"github.com/doni-app/doni/libs/service-kit-go/consumer"
	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
	"github.com/doni-app/doni/libs/service-kit-go/kittest"
	"github.com/doni-app/doni/libs/service-kit-go/postgres"
)

const userRegistered = "doni.identity.v1.UserRegistered"

// O serviço de teste grava uma linha por boas-vindas, na mesma transação.
const welcomes = `CREATE TABLE welcomes (user_id uuid PRIMARY KEY)`

var seq atomic.Int64

type env struct {
	t       *testing.T
	broker  string
	pool    *pgxpool.Pool
	topic   string
	service string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	n := seq.Add(1)
	e := &env{
		t:       t,
		broker:  kittest.Kafka(t),
		pool:    kittest.Postgres(t, consumer.InboxSchema, welcomes),
		topic:   fmt.Sprintf("doni.identity%d.v1", n),
		service: fmt.Sprintf("notification%d", n),
	}
	kittest.CreateTopics(t, e.broker, e.topic, "doni.dlq."+e.service)
	return e
}

// welcome é o handler: decodifica e grava com a conexão do ctx.
func (e *env) welcome(ctx context.Context, m consumer.Message) error {
	var ev identityv1.UserRegistered
	if err := consumer.Decode(m, &ev); err != nil {
		return err
	}
	_, err := postgres.Conn(ctx, e.pool).Exec(ctx, "INSERT INTO welcomes VALUES ($1)", ev.GetUserId())
	return err
}

// start roda o consumidor até o fim do teste.
func (e *env) start(handlers map[string]consumer.Handler) *consumer.Consumer {
	e.t.Helper()
	c, err := consumer.New(consumer.Options{
		Service: e.service, Brokers: []string{e.broker}, Topics: []string{e.topic},
		Pool: e.pool, Handlers: handlers,
		Backoff: []time.Duration{10 * time.Millisecond, 10 * time.Millisecond, 10 * time.Millisecond},
	})
	require.NoError(e.t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	e.t.Cleanup(func() {
		cancel()
		require.NoError(e.t, <-done)
		c.Close()
	})
	return c
}

type event struct {
	id      uuid.UUID
	typ     string
	payload []byte
	headers map[string]string
}

func registered(userID uuid.UUID) event {
	payload, _ := proto.Marshal(&identityv1.UserRegistered{UserId: userID.String()})
	return event{id: uuid.NewV7(), typ: userRegistered, payload: payload}
}

func (e *env) publish(ctx context.Context, ev event) {
	e.t.Helper()
	headers := []kgo.RecordHeader{
		{Key: "ce_specversion", Value: []byte("1.0")},
		{Key: "ce_source", Value: []byte("identity")},
		{Key: "ce_time", Value: []byte(time.Now().UTC().Format(time.RFC3339Nano))},
	}
	if ev.id != uuid.Nil() {
		headers = append(headers, kgo.RecordHeader{Key: "ce_id", Value: []byte(ev.id.String())})
	}
	if ev.typ != "" {
		headers = append(headers, kgo.RecordHeader{Key: "ce_type", Value: []byte(ev.typ)})
	}
	for k, v := range ev.headers {
		headers = append(headers, kgo.RecordHeader{Key: k, Value: []byte(v)})
	}
	client, err := kgo.NewClient(kgo.SeedBrokers(e.broker))
	require.NoError(e.t, err)
	defer client.Close()
	rec := &kgo.Record{Topic: e.topic, Key: []byte("key"), Value: ev.payload, Headers: headers}
	require.NoError(e.t, client.ProduceSync(ctx, rec).FirstErr())
}

func (e *env) count(table string) int {
	var n int
	require.NoError(e.t, e.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n))
	return n
}

// dlq lê o que chegou na DLQ do serviço até o prazo.
func (e *env) dlq(want int) []*kgo.Record {
	e.t.Helper()
	client, err := kgo.NewClient(kgo.SeedBrokers(e.broker), kgo.ConsumeTopics("doni.dlq."+e.service),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	require.NoError(e.t, err)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var records []*kgo.Record
	for len(records) < want && ctx.Err() == nil {
		records = append(records, client.PollFetches(ctx).Records()...)
	}
	return records
}

func header(r *kgo.Record, key string) string {
	for _, h := range r.Headers {
		if h.Key == key {
			return string(h.Value)
		}
	}
	return ""
}

func TestConsumer_HandlesEachEventOnceEvenIfDelivered_Twice(t *testing.T) {
	e := newEnv(t)
	var calls atomic.Int32
	e.start(map[string]consumer.Handler{userRegistered: func(ctx context.Context, m consumer.Message) error {
		calls.Add(1)
		return e.welcome(ctx, m)
	}})

	ev := registered(uuid.NewV7())
	e.publish(context.Background(), ev)
	e.publish(context.Background(), ev) // o mesmo ce_id: o Debezium entrega pelo menos uma vez
	e.publish(context.Background(), registered(uuid.NewV7()))

	require.Eventually(t, func() bool { return e.count("welcomes") == 2 }, 20*time.Second, 50*time.Millisecond)
	time.Sleep(200 * time.Millisecond)
	assert.Equal(t, int32(2), calls.Load())
	assert.Equal(t, 2, e.count("inbox"))
}

func TestConsumer_RetriesAndKeepsTheInboxAndTheChangeTogether(t *testing.T) {
	e := newEnv(t)
	var calls atomic.Int32
	e.start(map[string]consumer.Handler{userRegistered: func(ctx context.Context, m consumer.Message) error {
		if err := e.welcome(ctx, m); err != nil {
			return err
		}
		if calls.Add(1) < 3 {
			return errors.New("smtp down") // gravou, mas falhou: tudo volta
		}
		return nil
	}})

	e.publish(context.Background(), registered(uuid.NewV7()))

	require.Eventually(t, func() bool { return calls.Load() == 3 }, 20*time.Second, 20*time.Millisecond)
	require.Eventually(t, func() bool { return e.count("welcomes") == 1 }, 5*time.Second, 20*time.Millisecond)
	assert.Equal(t, 1, e.count("inbox"))
}

func TestConsumer_AfterTheRetriesSendsToTheDLQAndMovesOn(t *testing.T) {
	e := newEnv(t)
	var calls atomic.Int32
	e.start(map[string]consumer.Handler{userRegistered: func(ctx context.Context, m consumer.Message) error {
		if calls.Add(1) <= 4 {
			return errors.New("database is down")
		}
		return e.welcome(ctx, m)
	}})

	bad := registered(uuid.NewV7())
	e.publish(context.Background(), bad)
	e.publish(context.Background(), registered(uuid.NewV7()))

	records := e.dlq(1)
	require.Len(t, records, 1)
	r := records[0]
	assert.Equal(t, bad.payload, r.Value)
	assert.Equal(t, bad.id.String(), header(r, "ce_id"))
	assert.Equal(t, e.topic, header(r, "doni_dlq_topic"))
	assert.Equal(t, "0", header(r, "doni_dlq_offset"))
	assert.Equal(t, "4", header(r, "doni_dlq_attempts"), "1 + 3 tentativas")
	assert.Equal(t, "database is down", header(r, "doni_dlq_error"))
	require.Eventually(t, func() bool { return e.count("welcomes") == 1 }, 10*time.Second, 20*time.Millisecond)
	assert.Equal(t, 1, e.count("inbox"), "o evento da DLQ não fica na inbox")
}

func TestConsumer_DomainErrorsAndBadPayloadsGoStraightToTheDLQ(t *testing.T) {
	e := newEnv(t)
	errAlreadyWelcomed := domainerr.Rule("ALREADY_WELCOMED")
	var calls atomic.Int32
	e.start(map[string]consumer.Handler{userRegistered: func(ctx context.Context, m consumer.Message) error {
		calls.Add(1)
		if err := e.welcome(ctx, m); err != nil {
			return err
		}
		return errAlreadyWelcomed
	}})

	e.publish(context.Background(), registered(uuid.NewV7()))
	e.publish(context.Background(), event{id: uuid.NewV7(), typ: userRegistered, payload: []byte{0xff, 0xff}})

	records := e.dlq(2)
	require.Len(t, records, 2)
	assert.Equal(t, "ALREADY_WELCOMED", header(records[0], "doni_dlq_error"))
	assert.Equal(t, "1", header(records[0], "doni_dlq_attempts"))
	assert.Contains(t, header(records[1], "doni_dlq_error"), "decode doni.identity.v1.UserRegistered")
	assert.Equal(t, "1", header(records[1], "doni_dlq_attempts"))
	assert.Equal(t, int32(2), calls.Load(), "uma chamada por evento, sem novas tentativas")
	assert.Equal(t, 0, e.count("welcomes"))
}

func TestConsumer_EventsWithoutEnvelopeGoToTheDLQ(t *testing.T) {
	e := newEnv(t)
	e.start(map[string]consumer.Handler{userRegistered: e.welcome})

	e.publish(context.Background(), event{typ: userRegistered}) // sem ce_id

	records := e.dlq(1)
	require.Len(t, records, 1)
	assert.Equal(t, "missing or invalid ce_id header", header(records[0], "doni_dlq_error"))
}

func TestConsumer_IgnoresTypesWithoutHandler(t *testing.T) {
	e := newEnv(t)
	e.start(map[string]consumer.Handler{userRegistered: e.welcome})

	e.publish(context.Background(), event{id: uuid.NewV7(), typ: "doni.identity.v1.ProfileUpdated"})
	e.publish(context.Background(), registered(uuid.NewV7()))

	require.Eventually(t, func() bool { return e.count("welcomes") == 1 }, 20*time.Second, 20*time.Millisecond)
	assert.Equal(t, 1, e.count("inbox"))
}

func TestConsumer_ContinuesTheTraceFromTheEvent(t *testing.T) {
	otel.SetTextMapPropagator(propagation.TraceContext{})
	otel.SetTracerProvider(sdktrace.NewTracerProvider())
	e := newEnv(t)
	var mu sync.Mutex
	var seen trace.SpanContext
	e.start(map[string]consumer.Handler{userRegistered: func(ctx context.Context, m consumer.Message) error {
		mu.Lock()
		seen = trace.SpanContextFromContext(ctx)
		mu.Unlock()
		return e.welcome(ctx, m)
	}})

	ev := registered(uuid.NewV7())
	ev.headers = map[string]string{"traceparent": "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"}
	e.publish(context.Background(), ev)

	require.Eventually(t, func() bool { return e.count("welcomes") == 1 }, 20*time.Second, 20*time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", seen.TraceID().String())
}

func TestConsumer_CheckPingsTheBroker(t *testing.T) {
	e := newEnv(t)
	c := e.start(map[string]consumer.Handler{})

	require.NoError(t, c.Check()(context.Background()))
}

func TestConsumer_StopsDuringTheRetryWaitWhenShuttingDown(t *testing.T) {
	e := newEnv(t)
	c, err := consumer.New(consumer.Options{
		Service: e.service, Brokers: []string{e.broker}, Topics: []string{e.topic}, Pool: e.pool,
		Backoff: []time.Duration{time.Hour},
		Handlers: map[string]consumer.Handler{userRegistered: func(context.Context, consumer.Message) error {
			return errors.New("down")
		}},
	})
	require.NoError(t, err)
	defer c.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()

	e.publish(context.Background(), registered(uuid.NewV7()))
	time.Sleep(2 * time.Second) // o handler falha e o consumidor espera 1 h
	cancel()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run não parou durante a espera")
	}
}

func TestIsPermanent(t *testing.T) {
	assert.True(t, consumer.IsPermanent(consumer.Permanent(errors.New("bad payload"))))
	assert.True(t, consumer.IsPermanent(fmt.Errorf("handle: %w", domainerr.Rule("X"))))
	assert.False(t, consumer.IsPermanent(errors.New("connection refused")))
}
