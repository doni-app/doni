// Package usecase tem a interface comum dos casos de uso e o Instrumented
// (ADR 0046).
//
// Todo caso de uso tem Execute(ctx, input) → (output, error). O Instrumented
// embrulha qualquer um com rastreio, métrica e log, num lugar só:
//
//	accept := usecase.Instrumented(command.AcceptDonation{Donations: repo}, usecase.WithLogger(logger))
//
// O resultado aparece igual ao do kit TS, para os painéis servirem às duas
// linguagens:
//
//	span      use_case AcceptDonation
//	métrica   doni.use_case.duration (s), com doni.use_case, doni.use_case.outcome e error.type
//	outcome   ok | domain_error | exception
//
// "exception" é o erro inesperado (não é de domínio) ou um panic. O erro de
// domínio não marca o span como falha: é uma resposta esperada.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
)

// UseCase é a interface comum a todos os casos de uso.
type UseCase[I, O any] interface {
	Execute(ctx context.Context, in I) (O, error)
}

// Func transforma uma função num UseCase. Útil em testes.
type Func[I, O any] func(ctx context.Context, in I) (O, error)

// Execute chama a função.
func (f Func[I, O]) Execute(ctx context.Context, in I) (O, error) { return f(ctx, in) }

type options struct {
	name   string
	logger *slog.Logger
}

// Option ajusta o Instrumented.
type Option func(*options)

// WithName troca o nome nos spans, métricas e logs. Padrão: o nome do tipo.
func WithName(name string) Option { return func(o *options) { o.name = name } }

// WithLogger liga os logs. Sem ele, só há span e métrica.
func WithLogger(logger *slog.Logger) Option { return func(o *options) { o.logger = logger } }

const scope = "github.com/doni-app/doni/libs/service-kit-go/usecase"

// Outcome é o resultado de uma execução.
const (
	outcomeOK          = "ok"
	outcomeDomainError = "domain_error"
	outcomeException   = "exception"
)

// Instrumented embrulha o caso de uso com span, métrica e log.
func Instrumented[I, O any](uc UseCase[I, O], opts ...Option) UseCase[I, O] {
	o := options{name: typeName(uc)}
	for _, opt := range opts {
		opt(&o)
	}
	// O global do OTel repassa os instrumentos ao SDK, mesmo se o SDK for
	// ligado depois daqui.
	duration, err := otel.Meter(scope).Float64Histogram(
		"doni.use_case.duration",
		metric.WithDescription("Duração de cada execução de caso de uso"),
		metric.WithUnit("s"),
	)
	if err != nil {
		otel.Handle(err)
	}
	return &instrumented[I, O]{inner: uc, opts: o, tracer: otel.Tracer(scope), duration: duration}
}

type instrumented[I, O any] struct {
	inner    UseCase[I, O]
	opts     options
	tracer   trace.Tracer
	duration metric.Float64Histogram
}

func (u *instrumented[I, O]) Execute(ctx context.Context, in I) (out O, err error) {
	name := u.opts.name
	ctx, span := u.tracer.Start(ctx, "use_case "+name)
	start := time.Now()
	attrs := []attribute.KeyValue{attribute.String("doni.use_case", name)}
	outcome := outcomeOK

	defer func() {
		if r := recover(); r != nil {
			outcome = outcomeException
			attrs = append(attrs, attribute.String("error.type", "panic"))
			span.RecordError(fmt.Errorf("panic: %v", r), trace.WithStackTrace(true))
			span.SetStatus(codes.Error, "panic")
			u.logError(ctx, name, fmt.Errorf("panic: %v", r))
			u.finish(ctx, span, start, attrs, outcome)
			panic(r)
		}
		u.finish(ctx, span, start, attrs, outcome)
	}()

	out, err = u.inner.Execute(ctx, in)
	if err == nil {
		return out, nil
	}
	if de, ok := domainerr.As(err); ok {
		// Erro esperado: não marca o span como falha.
		outcome = outcomeDomainError
		attrs = append(attrs, attribute.String("error.type", de.Code))
		if u.opts.logger != nil {
			u.opts.logger.InfoContext(ctx, "use case returned a domain error",
				slog.String("use_case", name), slog.String("error_code", de.Code))
		}
		return out, err
	}
	outcome = outcomeException
	attrs = append(attrs, attribute.String("error.type", errorType(err)))
	span.RecordError(err)
	span.SetStatus(codes.Error, "")
	u.logError(ctx, name, err)
	return out, err
}

func (u *instrumented[I, O]) finish(ctx context.Context, span trace.Span, start time.Time, attrs []attribute.KeyValue, outcome string) {
	attrs = append(attrs, attribute.String("doni.use_case.outcome", outcome))
	span.SetAttributes(attrs...)
	span.End()
	if u.duration != nil {
		u.duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(attrs...))
	}
}

func (u *instrumented[I, O]) logError(ctx context.Context, name string, err error) {
	if u.opts.logger != nil {
		u.opts.logger.ErrorContext(ctx, "use case failed", slog.String("use_case", name), slog.Any("err", err))
	}
}

// typeName devolve o nome do tipo do caso de uso, sem o ponteiro.
func typeName(v any) string {
	t := reflect.TypeOf(v)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Name() == "" {
		return "anonymous"
	}
	return t.Name()
}

// errorType é o tipo do erro mais interno de uma corrente de fmt.Errorf
// (por exemplo, *pgconn.PgError), que diz mais que *fmt.wrapError.
func errorType(err error) string {
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return fmt.Sprintf("%T", err)
		}
		err = inner
	}
}
