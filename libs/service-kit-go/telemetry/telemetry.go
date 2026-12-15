// Package telemetry liga o OpenTelemetry do serviço (ADR 0031).
//
// Tudo vem das variáveis OTEL_* padrão, lidas pelo autoexport:
//
//	OTEL_EXPORTER_OTLP_ENDPOINT   para onde mandar (o coletor do cluster)
//	OTEL_TRACES_EXPORTER          otlp (padrão), console ou none
//	OTEL_METRICS_EXPORTER         otlp (padrão), console, prometheus ou none
//	OTEL_RESOURCE_ATTRIBUTES      atributos extras (deployment.environment.name=local)
//
// Logs não passam por aqui: saem em JSON no stdout e o coletor os lê
// (ADR 0081).
//
//	shutdown, err := telemetry.Start(ctx, telemetry.Options{Service: "notification", Logger: logger})
//	defer shutdown(context.Background()) // manda o que falta antes de sair
package telemetry

import (
	"context"
	"errors"
	"log/slog"

	"go.opentelemetry.io/contrib/exporters/autoexport"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

// Options configura o Start.
type Options struct {
	// Service vira o service.name.
	Service string
	// Logger recebe os erros internos do OTel (exportador fora do ar etc.).
	Logger *slog.Logger
}

// Shutdown manda o que falta e desliga os providers.
type Shutdown func(context.Context) error

// Start liga os providers globais de rastro e métrica e o propagador W3C
// (traceparent e baggage), que o kotel e o otelconnect usam.
func Start(ctx context.Context, opts Options) (Shutdown, error) {
	if opts.Logger != nil {
		logger := opts.Logger
		otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
			logger.Warn("opentelemetry error", slog.Any("err", err))
		}))
	}

	res, err := resource.Merge(
		resource.Default(),
		resource.NewSchemaless(semconv.ServiceName(opts.Service)),
	)
	if err != nil {
		return nil, err
	}
	// As variáveis OTEL_RESOURCE_ATTRIBUTES e OTEL_SERVICE_NAME vencem.
	if res, err = resource.Merge(res, resource.Environment()); err != nil {
		return nil, err
	}

	spans, err := autoexport.NewSpanExporter(ctx)
	if err != nil {
		return nil, err
	}
	reader, err := autoexport.NewMetricReader(ctx)
	if err != nil {
		return nil, errors.Join(err, spans.Shutdown(ctx))
	}

	tp := sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithBatcher(spans))
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithResource(res), sdkmetric.WithReader(reader))
	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	return func(ctx context.Context) error {
		return errors.Join(tp.Shutdown(ctx), mp.Shutdown(ctx))
	}, nil
}
