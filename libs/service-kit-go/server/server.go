// Package server monta o servidor HTTP do serviço: ConnectRPC, gRPC e
// gRPC-Web na mesma porta, os health checks e o desligamento limpo. É o
// equivalente Go do createService do kit TS.
//
//	srv, err := server.New(ctx, server.Options{
//		Service: "notification",
//		Port:    cfg.Port,
//		Logger:  logger,
//		Auth:    auth.Options{Issuer: cfg.AuthIssuer, Audience: cfg.AuthAudience},
//		Health:  health.New(health.Options{}).Add("postgres", postgres.Check(pool)),
//		Register: func(mux *http.ServeMux, opts connect.HandlerOption) {
//			mux.Handle(notificationv1connect.NewNotificationServiceHandler(handler, opts))
//		},
//	})
//	return srv.Run(ctx) // ctx de signal.NotifyContext(…, SIGTERM)
//
// Cada RPC passa pelos interceptors nesta ordem:
//
//	otelconnect ──▶ rpcerr ──▶ auth ──▶ protovalidate ──▶ handler
//	(span do RPC)  (erro→código) (JWT)   (invalid_argument)
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	"connectrpc.com/validate"

	"github.com/doni-app/doni/libs/service-kit-go/auth"
	"github.com/doni-app/doni/libs/service-kit-go/health"
	"github.com/doni-app/doni/libs/service-kit-go/rpcerr"
)

// Options configura o servidor.
type Options struct {
	Service string
	// Port padrão: 8080.
	Port int
	// Host padrão: todas as interfaces.
	Host   string
	Logger *slog.Logger
	Auth   auth.Options
	// Health padrão: sem verificações.
	Health *health.Health
	// Register põe os handlers no mux. Passe opts a cada handler gerado.
	Register func(mux *http.ServeMux, opts connect.HandlerOption)
	// ShutdownTimeout é quanto esperar os pedidos em andamento. Padrão: 20 s
	// (o Kubernetes espera 30 s antes de matar o pod).
	ShutdownTimeout time.Duration
}

// Server é o servidor montado.
type Server struct {
	opts    Options
	handler http.Handler
}

// New monta o mux com os interceptors e os health checks.
func New(ctx context.Context, opts Options) (*Server, error) {
	if opts.Register == nil {
		return nil, errors.New("server: Register is required")
	}
	if opts.Port == 0 {
		opts.Port = 8080
	}
	if opts.ShutdownTimeout == 0 {
		opts.ShutdownTimeout = 20 * time.Second
	}
	if opts.Health == nil {
		opts.Health = health.New(health.Options{})
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	otelInterceptor, err := otelconnect.NewInterceptor()
	if err != nil {
		return nil, fmt.Errorf("server: otelconnect: %w", err)
	}
	authInterceptor, err := auth.NewInterceptor(ctx, opts.Auth)
	if err != nil {
		return nil, err
	}
	interceptors := connect.WithInterceptors(
		otelInterceptor,
		rpcerr.ErrorInterceptor(opts.Logger),
		authInterceptor,
		validate.NewInterceptor(),
	)

	mux := http.NewServeMux()
	opts.Health.Register(mux)
	opts.Register(mux, interceptors)
	return &Server{opts: opts, handler: mux}, nil
}

// Handler devolve o mux, para testes com httptest.
func (s *Server) Handler() http.Handler { return s.handler }

// Run escuta até o ctx acabar e então desliga com calma: para de aceitar
// conexões e espera os pedidos em andamento até o ShutdownTimeout.
func (s *Server) Run(ctx context.Context) error {
	addr := net.JoinHostPort(s.opts.Host, strconv.Itoa(s.opts.Port))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("server: listen %s: %w", addr, err)
	}
	return s.Serve(ctx, listener)
}

// Serve é o Run com um listener pronto (porta 0 nos testes).
func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
	// HTTP/1.1 para Connect e gRPC-Web; HTTP/2 sem TLS para o gRPC.
	// O TLS termina no Envoy.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	srv := &http.Server{
		Handler:           s.handler,
		Protocols:         protocols,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}

	errs := make(chan error, 1)
	go func() { errs <- srv.Serve(listener) }()
	s.opts.Logger.InfoContext(ctx, "server started", slog.String("addr", listener.Addr().String()))

	select {
	case err := <-errs:
		return fmt.Errorf("server: %w", err)
	case <-ctx.Done():
	}
	s.opts.Logger.InfoContext(ctx, "server shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.opts.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server: shutdown: %w", err)
	}
	return nil
}
