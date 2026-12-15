package telemetry_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"

	"github.com/doni-app/doni/libs/service-kit-go/telemetry"
)

// O exportador console guarda o os.Stdout de quando o pacote carregou, então
// o teste roda o próprio binário num processo filho e lê a saída dele.
func TestStart_ExportsSpansWithTheServiceNameAndEnvAttributes(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestChildProcess$") //nolint:gosec // o próprio binário do teste
	cmd.Env = append(os.Environ(),
		"TELEMETRY_CHILD=1",
		"OTEL_TRACES_EXPORTER=console",
		"OTEL_METRICS_EXPORTER=none",
		"OTEL_RESOURCE_ATTRIBUTES=deployment.environment.name=test",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	var span struct {
		Name     string
		Resource map[string]string
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	require.Len(t, lines, 3, "traceparent, o span e PASS")
	assert.Regexp(t, `^traceparent=00-[0-9a-f]{32}-[0-9a-f]{16}-01$`, lines[0])
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &span))
	assert.Equal(t, "send welcome", span.Name)
	assert.Equal(t, "notification", span.Resource["service.name"])
	assert.Equal(t, "test", span.Resource["deployment.environment.name"])
}

func TestChildProcess(t *testing.T) {
	if os.Getenv("TELEMETRY_CHILD") != "1" {
		t.Skip("só roda como processo filho")
	}
	shutdown, err := telemetry.Start(context.Background(), telemetry.Options{Service: "notification"})
	require.NoError(t, err)

	ctx, span := otel.Tracer("test").Start(context.Background(), "send welcome")
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	fmt.Println("traceparent=" + carrier.Get("traceparent"))
	span.End()

	require.NoError(t, shutdown(context.Background()))
}

func TestStart_NoneExportersStillCreateValidSpans(t *testing.T) {
	t.Setenv("OTEL_TRACES_EXPORTER", "none")
	t.Setenv("OTEL_METRICS_EXPORTER", "none")

	shutdown, err := telemetry.Start(context.Background(), telemetry.Options{Service: "notification"})
	require.NoError(t, err)
	_, span := otel.Tracer("test").Start(context.Background(), "op")
	assert.True(t, span.SpanContext().IsValid())
	span.End()
	require.NoError(t, shutdown(context.Background()))
}
