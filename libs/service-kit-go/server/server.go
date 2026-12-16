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
//		Register: func(rpc *connect.Server) {
//			notificationv1connect.RegisterNotificationServiceHandler(rpc, handler)
//		},
//	})
//	return srv.Run(ctx) // ctx de signal.NotifyContext(…, SIGTERM)
//
// Por dentro, os handlers ficam num connect.Server (connect-go v2), que é
// montado no mux HTTP ao lado dos health checks:
//
//	http.ServeMux ─┬─ /livez, /readyz
//	               └─ connecthttp.Mount ──▶ connect.Server ──▶ handlers
//	                  (Connect, gRPC, gRPC-Web; até 4 MiB por mensagem)
//
// Cada RPC passa pelos interceptors nesta ordem:
//
//	otelconnect ──▶ rpcerr ──▶ auth ──▶ protovalidate ──▶ handler
//	(span do RPC)  (erro→código) (JWT)   (invalid_argument)
//
// Nos testes, Client devolve um cliente sem rede que passa pelos mesmos
// interceptors (connectinprocess).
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

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/connect/v2/connectinprocess"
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
	// Register põe os handlers gerados no servidor
	// (xv1connect.RegisterXServiceHandler(rpc, handler)).
	Register func(rpc *connect.Server)
	// ReadMaxBytes é o tamanho máximo de cada mensagem recebida. Padrão:
	// 4 MiB, o padrão do connect-go v2. Acima disso: resource_exhausted.
	// Arquivos e imagens não passam por RPC (vão para o armazenamento).
	ReadMaxBytes int
	// ShutdownTimeout é quanto esperar os pedidos em andamento. Padrão: 20 s
	// (o Kubernetes espera 30 s antes de matar o pod).
	ShutdownTimeout time.Duration
}

// Server é o servidor montado.
type Server struct {
	opts    Options
	rpc     *connect.Server
	handler http.Handler
}

// New monta o connect.Server com os interceptors e o mux com os health checks.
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
	if opts.ReadMaxBytes < 0 {
		return nil, errors.New("server: ReadMaxBytes must not be negative")
	}
	otelInterceptor, err := otelconnect.NewServerInterceptor()
	if err != nil {
		return nil, fmt.Errorf("server: otelconnect: %w", err)
	}
	authInterceptor, err := auth.NewServerInterceptor(ctx, opts.Auth)
	if err != nil {
		return nil, err
	}
	rpc := connect.NewServer(
		otelInterceptor,
		rpcerr.ServerInterceptor(opts.Logger),
		authInterceptor,
		validate.NewServerInterceptor(),
	)
	opts.Register(rpc)

	var mountOpts []connecthttp.Option
	// Zero no connecthttp quer dizer "sem limite"; aqui quer dizer "o padrão".
	if opts.ReadMaxBytes > 0 {
		mountOpts = append(mountOpts, connecthttp.WithReadMaxBytes(opts.ReadMaxBytes))
	}
	mux := http.NewServeMux()
	opts.Health.Register(mux)
	connecthttp.Mount(mux, rpc, mountOpts...)
	return &Server{opts: opts, rpc: rpc, handler: mux}, nil
}

// Handler devolve o mux, para testes com httptest.
func (s *Server) Handler() http.Handler { return s.handler }

// Client devolve um cliente sem rede, para testes: o RPC passa pelos mesmos
// interceptors (auth, protovalidate, erros), sem HTTP. Os headers vão pelo
// ctx (kittest.WithToken).
//
//	client := identityv1connect.NewIdentityServiceClient(srv.Client())
func (s *Server) Client() *connect.Client {
	return connect.NewClient(connectinprocess.New(s.rpc))
}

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
