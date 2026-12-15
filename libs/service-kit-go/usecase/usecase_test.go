package usecase_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
	"github.com/doni-app/doni/libs/service-kit-go/usecase"
)

var errCampaignNotDraft = domainerr.Rule("CAMPAIGN_NOT_DRAFT")

type (
	PublishInput  struct{ Status string }
	PublishOutput struct{ Status string }
)

type PublishCampaign struct{}

func (PublishCampaign) Execute(_ context.Context, in PublishInput) (PublishOutput, error) {
	switch in.Status {
	case "boom":
		return PublishOutput{}, fmt.Errorf("save campaign: %w", errors.ErrUnsupported)
	case "panic":
		panic("nil map")
	case "draft":
		return PublishOutput{Status: "published"}, nil
	default:
		return PublishOutput{}, fmt.Errorf("publish: %w", errCampaignNotDraft)
	}
}

type harness struct {
	spans  *tracetest.SpanRecorder
	reader *sdkmetric.ManualReader
	logs   *bytes.Buffer
	uc     usecase.UseCase[PublishInput, PublishOutput]
}

// Os testes trocam os providers globais, então não rodam em paralelo.
func setup(t *testing.T) *harness {
	t.Helper()
	spans := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		_ = mp.Shutdown(context.Background())
	})
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	return &harness{
		spans: spans, reader: reader, logs: logs,
		uc: usecase.Instrumented(PublishCampaign{}, usecase.WithLogger(logger)),
	}
}

func attr(kvs []attribute.KeyValue, key string) string {
	for _, kv := range kvs {
		if string(kv.Key) == key {
			return kv.Value.String()
		}
	}
	return ""
}

func TestInstrumented_OK_CreatesASpanNamedAfterTheType(t *testing.T) {
	h := setup(t)

	out, err := h.uc.Execute(context.Background(), PublishInput{Status: "draft"})

	require.NoError(t, err)
	assert.Equal(t, "published", out.Status)
	spans := h.spans.Ended()
	require.Len(t, spans, 1)
	assert.Equal(t, "use_case PublishCampaign", spans[0].Name())
	assert.Equal(t, "ok", attr(spans[0].Attributes(), "doni.use_case.outcome"))
	assert.Equal(t, codes.Unset, spans[0].Status().Code)
	assert.Empty(t, h.logs.String())
}

func TestInstrumented_DomainError_SpanNotFailedAndLogAtInfo(t *testing.T) {
	h := setup(t)

	_, err := h.uc.Execute(context.Background(), PublishInput{Status: "published"})

	require.ErrorIs(t, err, errCampaignNotDraft)
	span := h.spans.Ended()[0]
	assert.Equal(t, "domain_error", attr(span.Attributes(), "doni.use_case.outcome"))
	assert.Equal(t, "CAMPAIGN_NOT_DRAFT", attr(span.Attributes(), "error.type"))
	assert.Equal(t, codes.Unset, span.Status().Code)

	var line map[string]any
	require.NoError(t, json.Unmarshal(h.logs.Bytes(), &line))
	assert.Equal(t, "INFO", line["level"])
	assert.Equal(t, "PublishCampaign", line["use_case"])
	assert.Equal(t, "CAMPAIGN_NOT_DRAFT", line["error_code"])
}

func TestInstrumented_UnexpectedError_SpanFailedWithTheInnermostType(t *testing.T) {
	h := setup(t)

	_, err := h.uc.Execute(context.Background(), PublishInput{Status: "boom"})

	require.ErrorIs(t, err, errors.ErrUnsupported)
	span := h.spans.Ended()[0]
	assert.Equal(t, "exception", attr(span.Attributes(), "doni.use_case.outcome"))
	assert.Equal(t, "*errors.errorString", attr(span.Attributes(), "error.type"))
	assert.Equal(t, codes.Error, span.Status().Code)
	require.Len(t, span.Events(), 1)
	assert.Equal(t, "exception", span.Events()[0].Name)
	assert.Contains(t, h.logs.String(), `"level":"ERROR"`)
}

func TestInstrumented_Panic_RecordsAndPanicsAgain(t *testing.T) {
	h := setup(t)

	require.PanicsWithValue(t, "nil map", func() {
		_, _ = h.uc.Execute(context.Background(), PublishInput{Status: "panic"})
	})

	span := h.spans.Ended()[0]
	assert.Equal(t, "exception", attr(span.Attributes(), "doni.use_case.outcome"))
	assert.Equal(t, "panic", attr(span.Attributes(), "error.type"))
	assert.Equal(t, codes.Error, span.Status().Code)
}

func TestInstrumented_RecordsTheDurationWithNameAndOutcome(t *testing.T) {
	h := setup(t)
	_, _ = h.uc.Execute(context.Background(), PublishInput{Status: "draft"})
	_, _ = h.uc.Execute(context.Background(), PublishInput{Status: "published"})

	var rm metricdata.ResourceMetrics
	require.NoError(t, h.reader.Collect(context.Background(), &rm))
	require.Len(t, rm.ScopeMetrics, 1)
	m := rm.ScopeMetrics[0].Metrics[0]
	assert.Equal(t, "doni.use_case.duration", m.Name)
	assert.Equal(t, "s", m.Unit)
	hist, ok := m.Data.(metricdata.Histogram[float64])
	require.True(t, ok)
	outcomes := map[string]string{}
	for _, p := range hist.DataPoints {
		name, _ := p.Attributes.Value("doni.use_case")
		outcome, _ := p.Attributes.Value("doni.use_case.outcome")
		outcomes[outcome.AsString()] = name.AsString()
	}
	assert.Equal(t, map[string]string{"ok": "PublishCampaign", "domain_error": "PublishCampaign"}, outcomes)
}

func TestWithName_OverridesTheTypeName(t *testing.T) {
	h := setup(t)
	uc := usecase.Instrumented(usecase.Func[int, int](func(_ context.Context, n int) (int, error) {
		return n * 2, nil
	}), usecase.WithName("Double"))

	out, err := uc.Execute(context.Background(), 21)

	require.NoError(t, err)
	assert.Equal(t, 42, out)
	assert.Equal(t, "use_case Double", h.spans.Ended()[0].Name())
}
