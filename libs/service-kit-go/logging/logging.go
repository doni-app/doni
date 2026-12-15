// Package logging cria o logger dos serviços: log/slog em JSON numa linha,
// no stdout, com os campos do ADR 0081:
//
//	{"time":"2026-12-11T14:02:11.123Z","level":"info","service":"identity",
//	 "trace_id":"4bf9…","span_id":"00f0…","msg":"profile updated","user_id":"0193…"}
//
// trace_id e span_id saem do span ativo no context. Por isso, use sempre as
// funções com Context:
//
//	logger.InfoContext(ctx, "profile updated", "user_id", id)
//
// Nunca logue dado pessoal: só ids. Como rede de segurança, os campos de
// PersonalDataFields saem como "[redacted]", em qualquer grupo. Uma struct
// passada inteira (slog.Any("profile", p)) não é inspecionada: logue os
// campos um a um.
package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

// PersonalDataFields são nomes de campo que nunca aparecem com o valor.
// A mesma lista do kit TS.
var PersonalDataFields = []string{
	"name", "full_name", "display_name", "email", "phone", "cpf",
	"address", "birth_date", "password", "token", "authorization",
}

// Redacted é o que aparece no lugar do valor.
const Redacted = "[redacted]"

// Options configura o logger.
type Options struct {
	Service string
	// Level padrão: info.
	Level slog.Leveler
	// Writer padrão: stdout. Só para testes.
	Writer io.Writer
}

// New cria o logger.
func New(opts Options) *slog.Logger {
	w := opts.Writer
	if w == nil {
		w = os.Stdout
	}
	level := opts.Level
	if level == nil {
		level = slog.LevelInfo
	}
	json := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: replace})
	return slog.New(newTraceHandler(json)).With(slog.String("service", opts.Service))
}

func replace(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.LevelKey {
		// "info" em vez de "INFO", como nas outras linguagens.
		return slog.String(slog.LevelKey, strings.ToLower(a.Value.String()))
	}
	if slices.Contains(PersonalDataFields, a.Key) {
		return slog.String(a.Key, Redacted)
	}
	return a
}

// traceHandler põe trace_id e span_id do span ativo em cada linha, sempre
// no nível de cima do JSON, mesmo depois de um WithGroup.
type traceHandler struct {
	base    slog.Handler // o handler JSON, sem nada aplicado
	current slog.Handler // base com os With* aplicados
	ops     []func(slog.Handler) slog.Handler
	grouped bool
}

func newTraceHandler(base slog.Handler) *traceHandler {
	return &traceHandler{base: base, current: base}
}

func (h *traceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.current.Enabled(ctx, level)
}

func (h *traceHandler) Handle(ctx context.Context, r slog.Record) error {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return h.current.Handle(ctx, r)
	}
	ids := []slog.Attr{
		slog.String("trace_id", sc.TraceID().String()),
		slog.String("span_id", sc.SpanID().String()),
	}
	if !h.grouped {
		r.AddAttrs(ids...)
		return h.current.Handle(ctx, r)
	}
	// Com um grupo aberto, os atributos do registro entrariam no grupo.
	// Refaz a cadeia com os ids antes dos grupos (caso raro nos serviços).
	handler := h.base.WithAttrs(ids)
	for _, op := range h.ops {
		handler = op(handler)
	}
	return handler.Handle(ctx, r)
}

func (h *traceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h.with(func(x slog.Handler) slog.Handler { return x.WithAttrs(attrs) }, false)
}

func (h *traceHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return h.with(func(x slog.Handler) slog.Handler { return x.WithGroup(name) }, true)
}

func (h *traceHandler) with(op func(slog.Handler) slog.Handler, group bool) *traceHandler {
	return &traceHandler{
		base:    h.base,
		current: op(h.current),
		ops:     append(slices.Clip(h.ops), op),
		grouped: h.grouped || group,
	}
}
