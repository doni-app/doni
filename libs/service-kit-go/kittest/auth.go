package kittest

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"

	"github.com/doni-app/doni/libs/service-kit-go/auth"
)

// Emissor e audiência dos tokens de teste.
const (
	TestIssuer   = "https://auth.doni.local"
	TestAudience = "doni"
)

// Issuer faz o papel do Zitadel nos testes: assina tokens com uma chave RSA
// e entrega a chave pública para o auth, sem JWKS remoto.
//
//	issuer := kittest.NewIssuer(t)
//	srv, _ := server.New(ctx, server.Options{Auth: issuer.AuthOptions(), …})
//	client := identityv1connect.NewIdentityServiceClient(srv.Client())
//	res, err := client.GetMe(kittest.WithToken(ctx, issuer.Token(t, "345377791925026818")), &identityv1.GetMeRequest{})
type Issuer struct {
	key  jwk.Key
	keys jwk.Set
}

// NewIssuer cria um emissor com uma chave nova.
func NewIssuer(t testing.TB) *Issuer {
	t.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("kittest: rsa key: %v", err)
	}
	private, err := jwk.Import(raw)
	if err != nil {
		t.Fatalf("kittest: import key: %v", err)
	}
	if err := private.Set(jwk.KeyIDKey, "test"); err != nil {
		t.Fatalf("kittest: key id: %v", err)
	}
	if err := private.Set(jwk.AlgorithmKey, jwa.RS256()); err != nil {
		t.Fatalf("kittest: key alg: %v", err)
	}
	public, err := private.PublicKey()
	if err != nil {
		t.Fatalf("kittest: public key: %v", err)
	}
	keys := jwk.NewSet()
	if err := keys.AddKey(public); err != nil {
		t.Fatalf("kittest: key set: %v", err)
	}
	return &Issuer{key: private, keys: keys}
}

// AuthOptions configura o auth do servidor para aceitar os tokens deste emissor.
func (i *Issuer) AuthOptions(publicProcedures ...string) auth.Options {
	return auth.Options{Issuer: TestIssuer, Audience: TestAudience, Keys: i.keys, PublicProcedures: publicProcedures}
}

// Token assina um token válido por uma hora para o sub dado.
func (i *Issuer) Token(t testing.TB, sub string) string {
	t.Helper()
	tok, err := jwt.NewBuilder().Issuer(TestIssuer).Audience([]string{TestAudience}).
		Subject(sub).IssuedAt(time.Now()).Expiration(time.Now().Add(time.Hour)).Build()
	if err != nil {
		t.Fatalf("kittest: build token: %v", err)
	}
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), i.key))
	if err != nil {
		t.Fatalf("kittest: sign token: %v", err)
	}
	return string(signed)
}

// WithToken põe "Authorization: Bearer <token>" no próximo RPC feito com o
// ctx devolvido. Serve para clientes HTTP e sem rede.
func WithToken(ctx context.Context, token string) context.Context {
	ctx, info := connect.NewClientContext(ctx)
	info.RequestHeader().Set("Authorization", "Bearer "+token)
	return ctx
}
