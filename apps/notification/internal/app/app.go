// Package app monta o notification: lê as peças, liga os casos de uso às
// entradas (Kafka e ConnectRPC) e roda até o ctx acabar. O main só lê a
// configuração e chama Run; os testes chamam Run com Overrides.
//
//	Kafka doni.identity.v1 ──▶ consumer (kit) ──▶ entrypoint/kafka ──▶ CreateWelcome ──┐
//	app/web ──▶ server (kit) ──▶ entrypoint/rpc ──▶ ListMyNotifications ──────────────┤
//	                                                                     infrastructure/postgres
package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"time"

	"connectrpc.com/connect/v2"

	"github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1/notificationv1connect"
	"github.com/doni-app/doni/libs/service-kit-go/auth"
	"github.com/doni-app/doni/libs/service-kit-go/config"
	"github.com/doni-app/doni/libs/service-kit-go/consumer"
	"github.com/doni-app/doni/libs/service-kit-go/health"
	"github.com/doni-app/doni/libs/service-kit-go/logging"
	pgkit "github.com/doni-app/doni/libs/service-kit-go/postgres"
	"github.com/doni-app/doni/libs/service-kit-go/server"
	"github.com/doni-app/doni/libs/service-kit-go/usecase"

	"github.com/doni-app/doni/apps/notification/internal/application/command"
	"github.com/doni-app/doni/apps/notification/internal/application/query"
	"github.com/doni-app/doni/apps/notification/internal/entrypoint/kafka"
	"github.com/doni-app/doni/apps/notification/internal/entrypoint/rpc"
	"github.com/doni-app/doni/apps/notification/internal/infrastructure/clock"
	"github.com/doni-app/doni/apps/notification/internal/infrastructure/postgres"
)

// Name é o nome do serviço: logs, rastro, grupo de consumo e DLQ.
const Name = "notification"

// Config vem das variáveis de ambiente (ADR 0080).
type Config struct {
	config.Base
	DatabaseURL  string   `env:"DATABASE_URL,required"`
	KafkaBrokers []string `env:"KAFKA_BROKERS,required"`
	AuthIssuer   string   `env:"AUTH_ISSUER,required"`
	AuthAudience string   `env:"AUTH_AUDIENCE,required"`
}

// Overrides troca peças nos testes. O valor zero é a produção.
type Overrides struct {
	// Auth no lugar do JWKS do Zitadel (kittest.Issuer.AuthOptions).
	Auth *auth.Options
	// Listener no lugar da porta da Config (porta 0 nos testes).
	Listener net.Listener
	// IdentityTopic e ConsumerName separam os testes no mesmo Kafka.
	IdentityTopic string
	ConsumerName  string
	// Backoff do consumidor (curto nos testes).
	Backoff []time.Duration
	// LogWriter no lugar do stdout.
	LogWriter io.Writer
}

// Run roda o serviço até o ctx acabar. Se o consumidor ou o servidor
// pararem com erro, o outro para também, e o pod reinicia.
func Run(ctx context.Context, cfg Config, o Overrides) error {
	logger := logging.New(logging.Options{Service: Name, Level: cfg.LogLevel, Writer: o.LogWriter})
	pool, err := pgkit.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Casos de uso, com span, métrica e log em volta (Instrumented).
	createWelcome := usecase.Instrumented(command.CreateWelcome{
		Notifications: postgres.NewNotificationRepository(pool),
		Clock:         clock.System{},
	}, usecase.WithLogger(logger))
	listMyNotifications := usecase.Instrumented(query.ListMyNotifications{
		Notifications: postgres.NewNotificationReader(pool),
	}, usecase.WithLogger(logger))

	// Entrada pelo Kafka.
	events, err := consumer.New(consumer.Options{
		Service:  or(o.ConsumerName, Name),
		Brokers:  cfg.KafkaBrokers,
		Topics:   []string{or(o.IdentityTopic, kafka.IdentityTopic)},
		Handlers: kafka.Handlers(kafka.UseCases{CreateWelcome: createWelcome}),
		Pool:     pool,
		Logger:   logger,
		Backoff:  o.Backoff,
	})
	if err != nil {
		return err
	}
	defer events.Close()

	// Entrada pelo ConnectRPC.
	authOpts := auth.Options{Issuer: cfg.AuthIssuer, Audience: cfg.AuthAudience}
	if o.Auth != nil {
		authOpts = *o.Auth
	}
	checks := health.New(health.Options{OnCheckFailed: func(name string, err error) {
		logger.WarnContext(ctx, "readiness check failed", slog.String("check", name), slog.Any("err", err))
	}}).
		Add("postgres", pgkit.Check(pool)).
		Add("kafka", events.Check())
	handler := rpc.NewNotificationHandler(rpc.UseCases{ListMyNotifications: listMyNotifications})
	srv, err := server.New(ctx, server.Options{
		Service: Name,
		Port:    cfg.Port,
		Logger:  logger,
		Auth:    authOpts,
		Health:  checks,
		Register: func(s *connect.Server) {
			notificationv1connect.RegisterNotificationServiceHandler(s, handler)
		},
	})
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errs := make(chan error, 2)
	go func() { errs <- events.Run(ctx) }()
	go func() {
		if o.Listener != nil {
			errs <- srv.Serve(ctx, o.Listener)
			return
		}
		errs <- srv.Run(ctx)
	}()
	first := <-errs
	cancel()
	return errors.Join(first, <-errs)
}

func or(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}
