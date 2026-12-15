package outbox_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
	"github.com/doni-app/doni/libs/service-kit-go/kittest"
	"github.com/doni-app/doni/libs/service-kit-go/outbox"
	"github.com/doni-app/doni/libs/service-kit-go/postgres"
)

// statement tira os comentários, que explicam cada cópia do seu jeito.
func statement(sql string) string {
	var lines []string
	for l := range strings.Lines(sql) {
		if !strings.HasPrefix(l, "--") {
			lines = append(lines, l)
		}
	}
	return strings.TrimSpace(strings.Join(lines, ""))
}

func TestSchema_IsTheSameAsTheTypeScriptKit(t *testing.T) {
	ts, err := os.ReadFile("../../service-kit-ts/src/outbox/schema.sql")
	require.NoError(t, err)

	assert.Equal(t, statement(string(ts)), statement(outbox.Schema))
}

func TestRowAndInsert_WriteTheEventInsideTheTransaction(t *testing.T) {
	pool := kittest.Postgres(t, outbox.Schema)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	tp := sdktrace.NewTracerProvider()
	ctx, span := tp.Tracer("test").Start(context.Background(), "register")
	defer span.End()

	events := outbox.New(outbox.Options{Source: "identity", Topic: "doni.identity.v1"})
	userID := "345377791925026818" // o sub do Zitadel (ADR 0095)
	occurred := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	msg := &identityv1.UserRegistered{UserId: userID, OccurredAt: timestamppb.New(occurred)}

	err := postgres.NewTransactor(pool).Do(ctx, func(ctx context.Context) error {
		row, err := events.Row(ctx, outbox.Event{Message: msg, AggregateID: userID, OccurredAt: occurred})
		if err != nil {
			return err
		}
		return outbox.Insert(ctx, postgres.Conn(ctx, pool), row)
	})
	require.NoError(t, err)

	var (
		id                                     uuid.UUID
		aggregateID, topic, typ, source, tpStr string
		at                                     time.Time
		payload                                []byte
	)
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT id, topic, aggregate_id, type, source, occurred_at, traceparent, payload FROM outbox`,
	).Scan(&id, &topic, &aggregateID, &typ, &source, &at, &tpStr, &payload))

	assert.Equal(t, byte(7), id[6]>>4, "id em UUIDv7")
	assert.Equal(t, "doni.identity.v1", topic)
	assert.Equal(t, userID, aggregateID)
	assert.Equal(t, "doni.identity.v1.UserRegistered", typ)
	assert.Equal(t, "identity", source)
	assert.True(t, occurred.Equal(at))
	assert.Equal(t, "00-"+span.SpanContext().TraceID().String()+"-"+span.SpanContext().SpanID().String()+"-01", tpStr)
	var decoded identityv1.UserRegistered
	require.NoError(t, proto.Unmarshal(payload, &decoded))
	assert.True(t, proto.Equal(msg, &decoded))
}

func TestRow_WithoutASpanLeavesTraceparentNull(t *testing.T) {
	events := outbox.New(outbox.Options{Source: "identity", Topic: "doni.identity.v1"})

	row, err := events.Row(context.Background(), outbox.Event{Message: &identityv1.UserRegistered{}, AggregateID: "2930"})

	require.NoError(t, err)
	assert.Nil(t, row.Traceparent)
}
