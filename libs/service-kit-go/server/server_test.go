package server_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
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
	"github.com/doni-app/doni/libs/service-kit-go/server"
)

var errProfileNotFound = domainerr.NotFound("PROFILE_NOT_FOUND")

// identity imita o handler de um serviço: só traduz e devolve o erro.
type identity struct {
	identityv1connect.UnimplementedIdentityServiceHandler
}

func (identity) GetMe(ctx context.Context, _ *connect.Request[identityv1.GetMeRequest]) (*connect.Response[identityv1.GetMeResponse], error) {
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
	return connect.NewResponse(&identityv1.GetMeResponse{
		Profile: &identityv1.Profile{UserId: user.ID.String(), DisplayName: "Ana"},
	}), nil
}

func (identity) UpdateProfile(context.Context, *connect.Request[identityv1.UpdateProfileRequest]) (*connect.Response[identityv1.UpdateProfileResponse], error) {
	return connect.NewResponse(&identityv1.UpdateProfileResponse{}), nil
}

type fixture struct {
	url   string
	key   jwk.Key
	spans *tracetest.SpanRecorder
	stop  func() error
}

func start(t *testing.T) *fixture {
	t.Helper()
	spans := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))

	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	private, err := jwk.Import(raw)
	require.NoError(t, err)
	require.NoError(t, private.Set(jwk.KeyIDKey, "k1"))
	require.NoError(t, private.Set(jwk.AlgorithmKey, jwa.RS256()))
	public, err := private.PublicKey()
	require.NoError(t, err)
	keys := jwk.NewSet()
	require.NoError(t, keys.AddKey(public))

	ctx, cancel := context.WithCancel(context.Background())
	srv, err := server.New(ctx, server.Options{
		Service: "identity",
		Auth:    auth.Options{Issuer: "https://auth.doni.local", Audience: "doni", Keys: keys},
		Health:  health.New(health.Options{}).Add("postgres", func(context.Context) error { return nil }),
		Register: func(mux *http.ServeMux, opts connect.HandlerOption) {
			mux.Handle(identityv1connect.NewIdentityServiceHandler(identity{}, opts))
		},
	})
	require.NoError(t, err)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, listener) }()

	f := &fixture{url: "http://" + listener.Addr().String(), key: private, spans: spans}
	var once sync.Once
	var stopErr error
	f.stop = func() error {
		once.Do(func() { cancel(); stopErr = <-done })
		return stopErr
	}
	t.Cleanup(func() { _ = f.stop() })
	return f
}

func (f *fixture) token(t *testing.T, sub string) string {
	t.Helper()
	tok, err := jwt.NewBuilder().Issuer("https://auth.doni.local").Audience([]string{"doni"}).
		Subject(sub).Expiration(time.Now().Add(time.Hour)).Build()
	require.NoError(t, err)
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), f.key))
	require.NoError(t, err)
	return string(signed)
}

func getMe(t *testing.T, client identityv1connect.IdentityServiceClient, token string) (*connect.Response[identityv1.GetMeResponse], error) {
	t.Helper()
	req := connect.NewRequest(&identityv1.GetMeRequest{})
	if token != "" {
		req.Header().Set("Authorization", "Bearer "+token)
	}
	return client.GetMe(context.Background(), req)
}

func TestServer_AnswersConnectWithTheUserFromTheToken(t *testing.T) {
	f := start(t)
	client := identityv1connect.NewIdentityServiceClient(http.DefaultClient, f.url)

	res, err := getMe(t, client, f.token(t, "0193"))

	require.NoError(t, err)
	assert.Equal(t, "0193", res.Msg.GetProfile().GetUserId())
}

func TestServer_AnswersGRPCOverHTTP2WithoutTLS(t *testing.T) {
	f := start(t)
	protocols := new(http.Protocols)
	protocols.SetUnencryptedHTTP2(true)
	h2c := &http.Client{Transport: &http.Transport{Protocols: protocols}}
	client := identityv1connect.NewIdentityServiceClient(h2c, f.url, connect.WithGRPC())

	res, err := getMe(t, client, f.token(t, "0193"))

	require.NoError(t, err)
	assert.Equal(t, "0193", res.Msg.GetProfile().GetUserId())
}

func TestServer_TranslatesErrorsThroughTheInterceptors(t *testing.T) {
	f := start(t)
	client := identityv1connect.NewIdentityServiceClient(http.DefaultClient, f.url)

	_, err := getMe(t, client, "")
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))

	_, err = getMe(t, client, f.token(t, "404"))
	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	assert.Contains(t, err.Error(), "PROFILE_NOT_FOUND")

	_, err = getMe(t, client, f.token(t, "500"))
	assert.Equal(t, connect.CodeInternal, connect.CodeOf(err))
	assert.NotContains(t, err.Error(), "ana@x.com")
}

func TestServer_ValidatesWithProtovalidateInPortuguese(t *testing.T) {
	f := start(t)
	client := identityv1connect.NewIdentityServiceClient(http.DefaultClient, f.url)
	req := connect.NewRequest(&identityv1.UpdateProfileRequest{DisplayName: "A"})
	req.Header().Set("Authorization", "Bearer "+f.token(t, "0193"))

	_, err := client.UpdateProfile(context.Background(), req)

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Contains(t, err.Error(), "O nome precisa ter entre 2 e 80 letras.")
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
	client := identityv1connect.NewIdentityServiceClient(http.DefaultClient, f.url)
	res, err := http.Get(f.url + "/livez")
	require.NoError(t, err)
	_ = res.Body.Close()

	_, err = getMe(t, client, f.token(t, "0193"))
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
