// Package health tem o health check por HTTP, na porta do serviço (ADR 0079).
//
//   - GET /livez: o processo está de pé. Não confere nada de fora; se o banco
//     cair, reiniciar o pod não resolve.
//
//   - GET /readyz: roda as verificações (banco, Kafka) em paralelo. Se alguma
//     falhar, responde 503 e o Kubernetes para de mandar tráfego.
//
// Uso:
//
//	h := health.New(health.Options{})
//	h.Add("postgres", postgres.Check(pool))
//	h.Register(mux)
//
//	GET /readyz → 503 {"status":"fail","checks":{"postgres":"fail"}}
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Check falha devolvendo um erro. Recebe um context com o prazo.
type Check func(ctx context.Context) error

// Status de uma verificação ou do todo.
type Status string

const (
	StatusOK   Status = "ok"
	StatusFail Status = "fail"
)

// Readiness é a resposta do /readyz.
type Readiness struct {
	Status Status            `json:"status"`
	Checks map[string]Status `json:"checks"`
}

// Options configura o Health.
type Options struct {
	// Timeout de cada verificação. Padrão: 2 s.
	Timeout time.Duration
	// OnCheckFailed recebe a falha de cada verificação, para o log.
	OnCheckFailed func(name string, err error)
}

// Health guarda as verificações do serviço.
type Health struct {
	opts   Options
	mu     sync.RWMutex
	checks map[string]Check
}

// New cria um Health sem verificações (o /readyz responde ok).
func New(opts Options) *Health {
	if opts.Timeout <= 0 {
		opts.Timeout = 2 * time.Second
	}
	return &Health{opts: opts, checks: map[string]Check{}}
}

// Add registra uma verificação. Um nome repetido substitui a anterior.
func (h *Health) Add(name string, check Check) *Health {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checks[name] = check
	return h
}

// Ready roda todas as verificações em paralelo.
func (h *Health) Ready(ctx context.Context) Readiness {
	h.mu.RLock()
	checks := make(map[string]Check, len(h.checks))
	for name, c := range h.checks {
		checks[name] = c
	}
	h.mu.RUnlock()

	result := Readiness{Status: StatusOK, Checks: make(map[string]Status, len(checks))}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for name, check := range checks {
		wg.Go(func() {
			status := StatusOK
			if err := h.run(ctx, name, check); err != nil {
				status = StatusFail
				if h.opts.OnCheckFailed != nil {
					h.opts.OnCheckFailed(name, err)
				}
			}
			mu.Lock()
			result.Checks[name] = status
			if status == StatusFail {
				result.Status = StatusFail
			}
			mu.Unlock()
		})
	}
	wg.Wait()
	return result
}

// run devolve no prazo, mesmo que a verificação ignore o context.
func (h *Health) run(ctx context.Context, name string, check Check) (err error) {
	ctx, cancel := context.WithTimeout(ctx, h.opts.Timeout)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("health check %s panicked: %v", name, r)
			}
		}()
		done <- check(ctx)
	}()
	select {
	case err = <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("health check %s timed out after %s: %w", name, h.opts.Timeout, ctx.Err())
	}
}

// Register põe GET /livez e GET /readyz no mux.
func (h *Health) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]Status{"status": StatusOK})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		readiness := h.Ready(r.Context())
		code := http.StatusOK
		if readiness.Status != StatusOK {
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, readiness)
	})
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}
