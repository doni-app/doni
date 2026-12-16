package app_test

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/kittest"

	"github.com/doni-app/doni/apps/beneficiary/internal/app"
)

// O beneficiary inteiro, com o Postgres das migrações e o emissor de tokens no
// lugar do Zitadel: sobe, responde o health e desliga limpo.
func TestServesHealthOverTheMigratedDatabase(t *testing.T) {
	pool := kittest.Postgres(t, kittest.Migrations(t, "../../migrations")...)
	issuer := kittest.NewIssuer(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	url := "http://" + listener.Addr().String()

	authOpts := issuer.AuthOptions()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- app.Run(ctx, app.Config{DatabaseURL: kittest.PostgresURL(pool)}, app.Overrides{
			Auth:      &authOpts,
			Listener:  listener,
			LogWriter: &bytes.Buffer{},
		})
	}()

	for _, path := range []string{"/livez", "/readyz"} {
		require.Eventually(t, func() bool {
			res, err := http.Get(url + path)
			if err != nil {
				return false
			}
			_ = res.Body.Close()
			return res.StatusCode == http.StatusOK
		}, 10*time.Second, 50*time.Millisecond, path)
	}

	// As migrações criaram a tabela do kit.
	var n int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM outbox").Scan(&n))
	require.Zero(t, n)

	cancel()
	require.NoError(t, <-done)
}
