// O notification: cria e lista as notificações das pessoas (ADR 0015).
// Configuração em internal/app.Config; montagem em internal/app.Run.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/doni-app/doni/libs/service-kit-go/config"
	"github.com/doni-app/doni/libs/service-kit-go/telemetry"

	"github.com/doni-app/doni/apps/notification/internal/app"
)

func main() {
	// O Kubernetes manda SIGTERM antes de parar o pod.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "notification:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load[app.Config]()
	if err != nil {
		return err
	}
	// Antes de tudo, para o rastro pegar o consumidor e o servidor.
	shutdown, err := telemetry.Start(ctx, telemetry.Options{Service: app.Name})
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.WithoutCancel(ctx)) }()
	return app.Run(ctx, cfg, app.Overrides{})
}
