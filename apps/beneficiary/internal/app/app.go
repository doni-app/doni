// Package app monta o beneficiary: lê as peças, liga as entradas e roda até o ctx
// acabar. O main só lê a configuração e chama Run; os testes chamam Run com
// Overrides.
//
// Por enquanto é um esqueleto: o servidor só responde /livez e /readyz.
// Os casos de uso entram a partir do M2 (skills add-use-case-go e add-rpc).
package app

import (
	"context"
	"io"
	"log/slog"
	"net"

	"connectrpc.com/connect/v2"

	"github.com/doni-app/doni/libs/service-kit-go/auth"
	"github.com/doni-app/doni/libs/service-kit-go/config"
	"github.com/doni-app/doni/libs/service-kit-go/health"
	"github.com/doni-app/doni/libs/service-kit-go/logging"
	pgkit "github.com/doni-app/doni/libs/service-kit-go/postgres"
	"github.com/doni-app/doni/libs/service-kit-go/server"
)

// Name é o nome do serviço: logs e rastro.
const Name = "beneficiary"

// Config vem das variáveis de ambiente (ADR 0080).
type Config struct {
	config.Base
	DatabaseURL  string `env:"DATABASE_URL,required"`
	AuthIssuer   string `env:"AUTH_ISSUER,required"`
	AuthAudience string `env:"AUTH_AUDIENCE,required"`
}

// Overrides troca peças nos testes. O valor zero é a produção.
type Overrides struct {
	// Auth no lugar do JWKS do Zitadel (kittest.Issuer.AuthOptions).
	Auth *auth.Options
	// Listener no lugar da porta da Config (porta 0 nos testes).
	Listener net.Listener
	// LogWriter no lugar do stdout.
	LogWriter io.Writer
}

// Run roda o serviço até o ctx acabar.
func Run(ctx context.Context, cfg Config, o Overrides) error {
	logger := logging.New(logging.Options{Service: Name, Level: cfg.LogLevel, Writer: o.LogWriter})
	pool, err := pgkit.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	authOpts := auth.Options{Issuer: cfg.AuthIssuer, Audience: cfg.AuthAudience}
	if o.Auth != nil {
		authOpts = *o.Auth
	}
	checks := health.New(health.Options{OnCheckFailed: func(name string, err error) {
		logger.WarnContext(ctx, "readiness check failed", slog.String("check", name), slog.Any("err", err))
	}}).
		Add("postgres", pgkit.Check(pool))
	srv, err := server.New(ctx, server.Options{
		Service: Name,
		Port:    cfg.Port,
		Logger:  logger,
		Auth:    authOpts,
		Health:  checks,
		// Ainda sem RPC: o primeiro entra aqui, com a skill add-rpc.
		Register: func(*connect.Server) {},
	})
	if err != nil {
		return err
	}
	if o.Listener != nil {
		return srv.Serve(ctx, o.Listener)
	}
	return srv.Run(ctx)
}
