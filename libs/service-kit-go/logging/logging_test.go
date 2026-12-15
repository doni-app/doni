package logging_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/doni-app/doni/libs/service-kit-go/logging"
)

func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n")) {
		var m map[string]any
		require.NoError(t, json.Unmarshal(l, &m))
		out = append(out, m)
	}
	return out
}

func TestNew_WritesTheFieldsOfADR0081(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := logging.New(logging.Options{Service: "identity", Writer: buf})

	logger.InfoContext(context.Background(), "profile updated", "user_id", "0193")

	line := lines(t, buf)[0]
	assert.Equal(t, "info", line["level"])
	assert.Equal(t, "identity", line["service"])
	assert.Equal(t, "profile updated", line["msg"])
	assert.Equal(t, "0193", line["user_id"])
	_, err := time.Parse(time.RFC3339Nano, line["time"].(string))
	require.NoError(t, err)
	assert.NotContains(t, line, "trace_id")
}

func TestNew_AddsTraceAndSpanIDsFromTheContext(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := logging.New(logging.Options{Service: "identity", Writer: buf})
	tp := sdktrace.NewTracerProvider()
	ctx, span := tp.Tracer("test").Start(context.Background(), "op")
	defer span.End()

	logger.With("request", "x").WithGroup("g").InfoContext(ctx, "inside a span")

	logger.InfoContext(ctx, "without group")

	for _, line := range lines(t, buf) {
		assert.Equal(t, span.SpanContext().TraceID().String(), line["trace_id"])
		assert.Equal(t, span.SpanContext().SpanID().String(), line["span_id"])
		assert.Equal(t, "identity", line["service"])
	}
}

func TestNew_HidesPersonalDataAtAnyDepth(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := logging.New(logging.Options{Service: "identity", Writer: buf})

	logger.Info("registered",
		"email", "ana@exemplo.com",
		slog.Group("profile", "display_name", "Ana", "cpf", "123", "id", "0193"),
	)

	line := lines(t, buf)[0]
	assert.Equal(t, logging.Redacted, line["email"])
	profile := line["profile"].(map[string]any)
	assert.Equal(t, logging.Redacted, profile["display_name"])
	assert.Equal(t, logging.Redacted, profile["cpf"])
	assert.Equal(t, "0193", profile["id"])
	assert.NotContains(t, buf.String(), "ana@exemplo.com")
}

func TestNew_RespectsTheLevel(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := logging.New(logging.Options{Service: "identity", Writer: buf, Level: slog.LevelWarn})

	logger.Info("hidden")
	logger.Warn("shown")

	got := lines(t, buf)
	require.Len(t, got, 1)
	assert.Equal(t, "warn", got[0]["level"])
}
