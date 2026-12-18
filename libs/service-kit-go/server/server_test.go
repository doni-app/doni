package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
	"github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1/identityv1connect"
	"github.com/doni-app/doni/libs/service-kit-go/auth"
	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
	"github.com/doni-app/doni/libs/service-kit-go/health"
	"github.com/doni-app/doni/libs/service-kit-go/kittest"
	"github.com/doni-app/doni/libs/service-kit-go/server"
)

var errProfileNotFound = domainerr.NotFound("PROFILE_NOT_FOUND")

// identity imita o handler de um serviço: só traduz e devolve o erro.
type identity struct {
	identityv1connect.UnimplementedIdentityServiceHandler
}

func (identity) GetMe(ctx context.Context, _ *identityv1.GetMeRequest) (*identityv1.GetMeResponse, error) {
	user, err := auth.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	switch user.ID.String() {
	case "404":
		return nil, errProfileNotFound
	case "500":
		return nil, errors.New(`select from profiles where email = 'ana@x.com': connection reset`)
	}
	return &identityv1.GetMeResponse{
		Profile: &identityv1.Profile{UserId: user.ID.String(), DisplayName: "Ana"},
	}, nil
}

func (identity) UpdateProfile(context.Context, *identityv1.UpdateProfileRequest) (*identityv1.UpdateProfileResponse, error) {
	return &identityv1.UpdateProfileResponse{}, nil
}

type fixture struct {
	url    string
	srv    *server.Server
	issuer *kittest.Issuer
	spans  *tracetest.SpanRecorder
	stop   func() error
}

func start(t *testing.T, edit ...func(*server.Options)) *fixture {
	t.Helper()
	spans := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	issuer := kittest.NewIssuer(t)

	ctx, cancel := context.WithCancel(context.Background())
	opts := server.Options{
		Service: "identity",
		Auth:    issuer.AuthOptions(),
		Health:  health.New(health.Options{}).Add("postgres", func(context.Context) error { return nil }),
		Register: func(rpc *connect.Server) {
			identityv1connect.RegisterIdentityServiceHandler(rpc, identity{})
		},
	}
	for _, e := range edit {
		e(&opts)
	}
	srv, err := server.New(ctx, opts)
	require.NoError(t, err)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, listener) }()

	f := &fixture{url: "http://" + listener.Addr().String(), srv: srv, issuer: issuer, spans: spans}
	var once sync.Once
	var stopErr error
	f.stop = func() error {
		once.Do(func() { cancel(); stopErr = <-done })
		return stopErr
	}
	t.Cleanup(func() { _ = f.stop() })
	return f
}

// client fala com o servidor por HTTP, com as opções de transporte dadas.
func (f *fixture) client(httpClient connecthttp.HTTPClient, opts ...connecthttp.Option) identityv1connect.IdentityServiceClient {
	return identityv1connect.NewIdentityServiceClient(connect.NewClient(connecthttp.NewTransport(httpClient, f.url, opts...)))
}

// as devolve um ctx com o token de sub (ou sem token, se sub for "").
func (f *fixture) as(t *testing.T, sub string) context.Context {
	t.Helper()
	if sub == "" {
		return context.Background()
	}
	return kittest.WithToken(context.Background(), f.issuer.Token(t, sub))
}

func connectErr(t *testing.T, err error) *connect.Error {
	t.Helper()
	ce, ok := errors.AsType[*connect.Error](err)
	require.True(t, ok, "esperava um *connect.Error, veio %v", err)
	return ce
}

func TestServer_AnswersConnectWithTheUserFromTheToken(t *testing.T) {
	f := start(t)

	res, err := f.client(http.DefaultClient).GetMe(f.as(t, "0193"), &identityv1.GetMeRequest{})

	require.NoError(t, err)
	assert.Equal(t, "0193", res.GetProfile().GetUserId())
}

func TestServer_AnswersGRPCOverHTTP2WithoutTLS(t *testing.T) {
	f := start(t)
	protocols := new(http.Protocols)
	protocols.SetUnencryptedHTTP2(true)
	h2c := &http.Client{Transport: &http.Transport{Protocols: protocols}}

	res, err := f.client(h2c, connecthttp.WithGRPC()).GetMe(f.as(t, "0193"), &identityv1.GetMeRequest{})

	require.NoError(t, err)
	assert.Equal(t, "0193", res.GetProfile().GetUserId())
}

func TestServer_TranslatesErrorsThroughTheInterceptors(t *testing.T) {
	f := start(t)
	client := f.client(http.DefaultClient)

	_, err := client.GetMe(f.as(t, ""), &identityv1.GetMeRequest{})
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))

	_, err = client.GetMe(f.as(t, "404"), &identityv1.GetMeRequest{})
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	assert.Equal(t, "PROFILE_NOT_FOUND", connectErr(t, err).Message())

	_, err = client.GetMe(f.as(t, "500"), &identityv1.GetMeRequest{})
	assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	assert.Equal(t, "internal error", connectErr(t, err).Message())
	assert.NotContains(t, err.Error(), "ana@x.com")
}

func TestServer_RejectsMissingTokenBeforeReadingTheBody(t *testing.T) {
	f := start(t)

	// Um corpo que nem é JSON: sem token, a resposta é unauthenticated, não
	// um erro de decodificação. O auth roda antes de o corpo ser lido.
	res, err := http.Post(f.url+identityv1connect.IdentityServiceGetMeProcedure, "application/json", strings.NewReader("{not json"))
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	var body map[string]any
	require.NoError(t, json.NewDecoder(res.Body).Decode(&body))

	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	assert.Equal(t, "unauthenticated", body["code"])
}

func TestServer_ValidatesWithProtovalidateInPortuguese(t *testing.T) {
	f := start(t)

	_, err := f.client(http.DefaultClient).UpdateProfile(f.as(t, "0193"), &identityv1.UpdateProfileRequest{DisplayName: "A"})

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Contains(t, err.Error(), "O nome precisa ter entre 2 e 80 letras.")
}

func TestServer_LimitsMessagesTo4MiBByDefault(t *testing.T) {
	f := start(t)
	huge := &identityv1.UpdateProfileRequest{DisplayName: strings.Repeat("a", 5<<20)}

	_, err := f.client(http.DefaultClient).UpdateProfile(f.as(t, "0193"), huge)

	assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
}

func TestServer_ReadMaxBytesChangesTheLimit(t *testing.T) {
	f := start(t, func(o *server.Options) { o.ReadMaxBytes = 1024 })
	big := &identityv1.UpdateProfileRequest{DisplayName: strings.Repeat("a", 2048)}

	_, err := f.client(http.DefaultClient).UpdateProfile(f.as(t, "0193"), big)

	assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
}

func TestServer_RejectsNegativeReadMaxBytes(t *testing.T) {
	_, err := server.New(context.Background(), server.Options{ReadMaxBytes: -1, Register: func(*connect.Server) {}})

	require.Error(t, err)
}

func TestServer_ClientCallsWithoutNetworkThroughTheSameInterceptors(t *testing.T) {
	f := start(t)
	client := identityv1connect.NewIdentityServiceClient(f.srv.Client())

	res, err := client.GetMe(f.as(t, "0193"), &identityv1.GetMeRequest{})
	require.NoError(t, err)
	assert.Equal(t, "0193", res.GetProfile().GetUserId())

	_, err = client.GetMe(f.as(t, ""), &identityv1.GetMeRequest{})
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))

	_, err = client.GetMe(f.as(t, "404"), &identityv1.GetMeRequest{})
	assert.Equal(t, "PROFILE_NOT_FOUND", connectErr(t, err).Message())

	_, err = client.UpdateProfile(f.as(t, "0193"), &identityv1.UpdateProfileRequest{DisplayName: "A"})
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestServer_ServesHealthChecksWithoutToken(t *testing.T) {
	f := start(t)

	for _, path := range []string{"/livez", "/readyz"} {
		res, err := http.Get(f.url + path)
		require.NoError(t, err)
		var body map[string]any
		require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
		_ = res.Body.Close()
		assert.Equal(t, http.StatusOK, res.StatusCode, path)
		assert.Equal(t, "ok", body["status"], path)
	}
}

func TestServer_CreatesOneSpanPerRPCAndNoneForHealth(t *testing.T) {
	f := start(t)
	res, err := http.Get(f.url + "/livez")
	require.NoError(t, err)
	_ = res.Body.Close()

	_, err = f.client(http.DefaultClient).GetMe(f.as(t, "0193"), &identityv1.GetMeRequest{})
	require.NoError(t, err)

	var names []string
	for _, s := range f.spans.Ended() {
		names = append(names, s.Name())
	}
	assert.Equal(t, []string{"doni.identity.v1.IdentityService/GetMe"}, names)
}

func TestServer_StopsWhenTheContextEnds(t *testing.T) {
	f := start(t)

	require.NoError(t, f.stop())

	res, err := http.Get(f.url + "/livez")
	if err == nil {
		_ = res.Body.Close()
	}
	require.Error(t, err)
}

// slowIdentity responde só quando o teste deixa.
type slowIdentity struct {
	identityv1connect.UnimplementedIdentityServiceHandler
	started, release chan struct{}
}

func (s slowIdentity) GetMe(ctx context.Context, _ *identityv1.GetMeRequest) (*identityv1.GetMeResponse, error) {
	close(s.started)
	<-s.release
	// O desligamento não pode cancelar o pedido: o banco usaria este ctx.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &identityv1.GetMeResponse{Profile: &identityv1.Profile{UserId: "0193"}}, nil
}

func TestServer_FinishesTheRequestInProgressBeforeStopping(t *testing.T) {
	handler := slowIdentity{started: make(chan struct{}), release: make(chan struct{})}
	stopping := make(chan struct{})
	f := start(t, func(o *server.Options) {
		o.Logger = slog.New(notifyOn{message: "server shutting down", seen: stopping})
		o.Register = func(rpc *connect.Server) {
			identityv1connect.RegisterIdentityServiceHandler(rpc, handler)
		}
	})
	ctx := f.as(t, "0193")
	answered := make(chan error, 1)
	go func() {
		_, err := f.client(http.DefaultClient).GetMe(ctx, &identityv1.GetMeRequest{})
		answered <- err
	}()
	<-handler.started

	stopped := make(chan error, 1)
	go func() { stopped <- f.stop() }()
	<-stopping
	select {
	case err := <-stopped:
		t.Fatalf("o servidor parou com um pedido em andamento: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(handler.release)

	require.NoError(t, <-answered)
	require.NoError(t, <-stopped)
}

// notifyOn fecha seen quando a mensagem aparece no log.
type notifyOn struct {
	slog.Handler
	message string
	seen    chan struct{}
}

func (notifyOn) Enabled(context.Context, slog.Level) bool { return true }

func (n notifyOn) Handle(_ context.Context, r slog.Record) error {
	if r.Message == n.message {
		close(n.seen)
	}
	return nil
}
