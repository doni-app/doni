package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectinprocess"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/doni-app/doni/libs/service-kit-go/auth"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

const (
	issuer    = "https://auth.doni.local"
	audience  = "doni"
	procedure = "/doni.identity.v1.IdentityService/GetMe"
	public    = "/doni.campaign.v1.CampaignService/ListCampaigns"
)

type signer struct {
	private jwk.Key
	public  jwk.Set
}

func newSigner(t *testing.T, kid string) signer {
	t.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	private, err := jwk.Import(raw)
	require.NoError(t, err)
	require.NoError(t, private.Set(jwk.KeyIDKey, kid))
	require.NoError(t, private.Set(jwk.AlgorithmKey, jwa.RS256()))
	pub, err := private.PublicKey()
	require.NoError(t, err)
	set := jwk.NewSet()
	require.NoError(t, set.AddKey(pub))
	return signer{private: private, public: set}
}

func (s signer) token(t *testing.T, edit func(*jwt.Builder) *jwt.Builder) string {
	t.Helper()
	b := jwt.NewBuilder().Issuer(issuer).Audience([]string{audience}).Subject("2930").
		IssuedAt(time.Now()).Expiration(time.Now().Add(time.Hour))
	if edit != nil {
		b = edit(b)
	}
	tok, err := b.Build()
	require.NoError(t, err)
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), s.private))
	require.NoError(t, err)
	return string(signed)
}

// call roda o interceptor num servidor sem rede e devolve o usuário que o
// handler viu.
func call(t *testing.T, i connect.ServerInterceptor, proc, header string) (auth.User, bool, error) {
	t.Helper()
	var user auth.User
	var found bool
	spec := connect.Spec{Procedure: proc, StreamType: connect.StreamTypeUnary}
	server := connect.NewServer(i)
	server.Register(connect.Method{Spec: spec, Handler: func(ctx context.Context, _ connect.Spec, stream connect.ServerStream) error {
		if err := stream.Receive(&emptypb.Empty{}); err != nil {
			return err
		}
		user, found = auth.MaybeCurrentUser(ctx)
		return stream.Send(&emptypb.Empty{})
	}})
	client := connect.NewClient(connectinprocess.New(server))
	ctx, info := connect.NewClientContext(context.Background())
	if header != "" {
		info.RequestHeader().Set("Authorization", header)
	}
	err := client.CallUnary(ctx, spec, &emptypb.Empty{}, &emptypb.Empty{})
	return user, found, err
}

func codeOf(err error) connect.Code { return connect.CodeOf(err) }

func withKeys(t *testing.T, s signer) connect.ServerInterceptor {
	t.Helper()
	i, err := auth.NewServerInterceptor(context.Background(), auth.Options{
		Issuer: issuer, Audience: audience, Keys: s.public, PublicProcedures: []string{public},
	})
	require.NoError(t, err)
	return i
}

func TestInterceptor_ValidTokenPutsTheUserInTheContext(t *testing.T) {
	s := newSigner(t, "k1")

	user, found, err := call(t, withKeys(t, s), procedure, "Bearer "+s.token(t, nil))

	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, "2930", user.ID.String())
}

func TestInterceptor_WithoutTokenIsUnauthenticatedUnlessPublic(t *testing.T) {
	s := newSigner(t, "k1")
	i := withKeys(t, s)

	_, _, err := call(t, i, procedure, "")
	assert.Equal(t, connect.CodeUnauthenticated, codeOf(err))

	_, found, err := call(t, i, public, "")
	require.NoError(t, err)
	assert.False(t, found)
}

func TestInterceptor_RejectsBadTokens(t *testing.T) {
	s := newSigner(t, "k1")
	other := newSigner(t, "k1")
	i := withKeys(t, s)
	cases := map[string]string{
		"vencido":          s.token(t, func(b *jwt.Builder) *jwt.Builder { return b.Expiration(time.Now().Add(-time.Hour)) }),
		"outro emissor":    s.token(t, func(b *jwt.Builder) *jwt.Builder { return b.Issuer("https://evil") }),
		"outra audiência":  s.token(t, func(b *jwt.Builder) *jwt.Builder { return b.Audience([]string{"other"}) }),
		"sem sub":          s.token(t, func(b *jwt.Builder) *jwt.Builder { return b.Subject("") }),
		"sub não numérico": s.token(t, func(b *jwt.Builder) *jwt.Builder { return b.Subject("0193b0c6-7d2e-7c3a-9f10-2b5d8e4a1c00") }),
		"outra chave":      other.token(t, nil),
		"lixo":             "not.a.jwt",
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := call(t, i, procedure, "Bearer "+token)
			assert.Equal(t, connect.CodeUnauthenticated, codeOf(err))
		})
	}
	// Num procedimento público, um token ruim também é recusado.
	_, _, err := call(t, i, public, "Bearer not.a.jwt")
	assert.Equal(t, connect.CodeUnauthenticated, codeOf(err))
}

func TestCurrentUser_UnauthenticatedWithoutUser(t *testing.T) {
	_, err := auth.CurrentUser(context.Background())
	assert.Equal(t, connect.CodeUnauthenticated, codeOf(err))

	u, err := auth.CurrentUser(auth.WithUser(context.Background(), auth.User{ID: id.MustParseUserID("1")}))
	require.NoError(t, err)
	assert.Equal(t, "1", u.ID.String())
}

// jwksServer serve o JWKS da vez; down faz responder 503.
type jwksServer struct {
	*httptest.Server
	set   atomic.Pointer[jwk.Set]
	down  atomic.Bool
	calls atomic.Int32
}

func newJWKSServer(t *testing.T) *jwksServer {
	t.Helper()
	s := &jwksServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.calls.Add(1)
		if s.down.Load() || r.URL.Path != "/oauth/v2/keys" {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(*s.set.Load())
	}))
	t.Cleanup(s.Close)
	return s
}

func remote(t *testing.T, server *jwksServer) connect.ServerInterceptor {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	i, err := auth.NewServerInterceptor(ctx, auth.Options{Issuer: issuer, Audience: audience, JWKSURL: server.URL + "/oauth/v2/keys"})
	require.NoError(t, err)
	return i
}

func TestInterceptor_FetchesTheZitadelJWKS(t *testing.T) {
	s := newSigner(t, "k1")
	server := newJWKSServer(t)
	server.set.Store(&s.public)

	user, _, err := call(t, remote(t, server), procedure, "Bearer "+s.token(t, nil))

	require.NoError(t, err)
	assert.Equal(t, "2930", user.ID.String())
}

func TestInterceptor_StartsWithZitadelDownAndAnswersUnavailable(t *testing.T) {
	s := newSigner(t, "k1")
	server := newJWKSServer(t)
	server.set.Store(&s.public)
	server.down.Store(true)

	_, _, err := call(t, remote(t, server), procedure, "Bearer "+s.token(t, nil))

	assert.Equal(t, connect.CodeUnavailable, codeOf(err))
}

func TestInterceptor_LoadingTheKeysDoesNotUseTheRotationRefetch(t *testing.T) {
	old := newSigner(t, "k1")
	server := newJWKSServer(t)
	server.set.Store(&old.public)
	server.down.Store(true)
	i := remote(t, server)
	// A busca em segundo plano falha: quem carrega as chaves é o primeiro pedido.
	require.Eventually(t, func() bool { return server.calls.Load() > 0 }, 5*time.Second, time.Millisecond)
	server.down.Store(false)
	_, _, err := call(t, i, procedure, "Bearer "+old.token(t, nil))
	require.NoError(t, err)

	rotated := newSigner(t, "k2")
	server.set.Store(&rotated.public)
	_, _, err = call(t, i, procedure, "Bearer "+rotated.token(t, nil))

	require.NoError(t, err)
}

func TestInterceptor_RefetchesWhenZitadelRotatesTheKey(t *testing.T) {
	old := newSigner(t, "k1")
	server := newJWKSServer(t)
	server.set.Store(&old.public)
	i := remote(t, server)
	_, _, err := call(t, i, procedure, "Bearer "+old.token(t, nil))
	require.NoError(t, err)

	rotated := newSigner(t, "k2")
	server.set.Store(&rotated.public)
	user, _, err := call(t, i, procedure, "Bearer "+rotated.token(t, nil))

	require.NoError(t, err)
	assert.Equal(t, "2930", user.ID.String())

	// Um segundo token desconhecido logo depois não faz outra busca.
	before := server.calls.Load()
	_, _, err = call(t, i, procedure, "Bearer "+newSigner(t, "k3").token(t, nil))
	assert.Equal(t, connect.CodeUnauthenticated, codeOf(err))
	assert.Equal(t, before, server.calls.Load())
}
