package health_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/health"
)

func get(t *testing.T, h *health.Health, path string) (int, map[string]any) {
	t.Helper()
	mux := http.NewServeMux()
	h.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return rec.Code, body
}

func ok(context.Context) error { return nil }

func TestLivez_AlwaysOKEvenWithAFailingCheck(t *testing.T) {
	h := health.New(health.Options{}).Add("postgres", func(context.Context) error { return errors.New("down") })

	code, body := get(t, h, "/livez")

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "ok", body["status"])
}

func TestReadyz_OKWhenEveryCheckPasses(t *testing.T) {
	h := health.New(health.Options{}).Add("postgres", ok).Add("kafka", ok)

	code, body := get(t, h, "/readyz")

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, map[string]any{"status": "ok", "checks": map[string]any{"postgres": "ok", "kafka": "ok"}}, body)
}

func TestReadyz_503SayingWhichCheckFailed(t *testing.T) {
	var failed []string
	h := health.New(health.Options{OnCheckFailed: func(name string, _ error) { failed = append(failed, name) }}).
		Add("postgres", func(context.Context) error { return errors.New("connection refused") }).
		Add("kafka", ok)

	code, body := get(t, h, "/readyz")

	assert.Equal(t, http.StatusServiceUnavailable, code)
	assert.Equal(t, map[string]any{"status": "fail", "checks": map[string]any{"postgres": "fail", "kafka": "ok"}}, body)
	assert.Equal(t, []string{"postgres"}, failed)
}

func TestReady_ChecksThatHangFailAtTheTimeout(t *testing.T) {
	var reason error
	h := health.New(health.Options{
		Timeout:       50 * time.Millisecond,
		OnCheckFailed: func(_ string, err error) { reason = err },
	}).Add("stuck", func(context.Context) error { time.Sleep(time.Second); return nil })

	start := time.Now()
	r := h.Ready(context.Background())

	assert.Equal(t, health.StatusFail, r.Status)
	assert.Less(t, time.Since(start), 500*time.Millisecond)
	require.ErrorIs(t, reason, context.DeadlineExceeded)
}

func TestReady_APanickingCheckFails(t *testing.T) {
	h := health.New(health.Options{}).Add("bad", func(context.Context) error { panic("nil pointer") })

	assert.Equal(t, health.StatusFail, h.Ready(context.Background()).Status)
}

func TestReady_RunsChecksInParallel(t *testing.T) {
	slow := func(context.Context) error { time.Sleep(100 * time.Millisecond); return nil }
	h := health.New(health.Options{}).Add("a", slow).Add("b", slow).Add("c", slow)

	start := time.Now()
	h.Ready(context.Background())

	assert.Less(t, time.Since(start), 250*time.Millisecond)
}
