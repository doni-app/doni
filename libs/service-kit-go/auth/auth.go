// Package auth valida o JWT do Zitadel dentro do serviço (ADR 0083).
//
// O Envoy já valida na borda, mas sem mTLS qualquer pod do cluster consegue
// chamar o serviço. Por isso o serviço confere de novo, com as chaves
// públicas (JWKS) do Zitadel em cache.
//
//	interceptor, err := auth.NewServerInterceptor(ctx, auth.Options{
//		Issuer:           cfg.AuthIssuer,   // http://auth.doni.localhost no ambiente local
//		Audience:         cfg.AuthAudience, // id do projeto no Zitadel
//		PublicProcedures: []string{"/doni.campaign.v1.CampaignService/ListCampaigns"},
//	})
//
//	// no handler:
//	user, err := auth.CurrentUser(ctx) // user.ID é o sub do token
//
// O serviço sobe mesmo com o Zitadel fora do ar: as chaves são buscadas em
// segundo plano. Enquanto não chegam, os pedidos com token recebem
// unavailable (a culpa não é de quem chamou). Um token com uma chave
// desconhecida (o Zitadel trocou a chave) faz o cache buscar de novo, no
// máximo uma vez a cada 30 s.
//
// No connect-go v2, o interceptor roda antes de o corpo do pedido ser lido:
// um pedido sem token é recusado sem o servidor decodificar a mensagem.
package auth

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/lestrrat-go/httprc/v3"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"

	"github.com/doni-app/doni/libs/service-kit-go/id"
)

// User é quem fez o pedido.
type User struct {
	// ID é o sub do token: o id do usuário no Zitadel (ADR 0095).
	ID id.UserID
	// Token traz as outras claims.
	Token jwt.Token
}

// Options configura a validação.
type Options struct {
	Issuer   string
	Audience string
	// JWKSURL padrão: Issuer + "/oauth/v2/keys", o JWKS do Zitadel.
	JWKSURL string
	// Keys substitui o JWKS remoto. Só para testes.
	Keys jwk.Set
	// PublicProcedures aceitam pedido sem token ("/pacote.Servico/Metodo").
	// Com token, o token é validado do mesmo jeito.
	PublicProcedures []string
}

// refetchCooldown é o intervalo mínimo entre buscas forçadas do JWKS.
const refetchCooldown = 30 * time.Second

type userKey struct{}

// NewServerInterceptor cria o interceptor. O ctx controla o cache das
// chaves: cancelado, o cache para de atualizar.
func NewServerInterceptor(ctx context.Context, opts Options) (connect.ServerInterceptor, error) {
	v := &verifier{opts: opts}
	if opts.Keys == nil {
		v.url = opts.JWKSURL
		if v.url == "" {
			v.url = opts.Issuer + "/oauth/v2/keys"
		}
		cache, err := jwk.NewCache(ctx, httprc.NewClient())
		if err != nil {
			return nil, fmt.Errorf("auth: create JWKS cache: %w", err)
		}
		if err := cache.Register(ctx, v.url, jwk.WithWaitReady(false)); err != nil {
			return nil, fmt.Errorf("auth: register JWKS: %w", err)
		}
		v.cache = cache
	}
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			var header string
			if info, ok := connect.CallInfoForServerContext(ctx); ok {
				header = info.RequestHeader().Get("Authorization")
			}
			ctx, err := v.authenticate(ctx, spec.Procedure, header)
			if err != nil {
				return err
			}
			return next(ctx, spec, stream)
		}
	}, nil
}

// CurrentUser devolve quem fez o pedido, ou unauthenticated.
func CurrentUser(ctx context.Context) (User, error) {
	if u, ok := MaybeCurrentUser(ctx); ok {
		return u, nil
	}
	return User{}, connect.NewError(connect.CodeUnauthenticated, "missing token")
}

// MaybeCurrentUser devolve o usuário, se houver (procedimento público sem token).
func MaybeCurrentUser(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey{}).(User)
	return u, ok
}

// WithUser põe um usuário no context. Para testes de handlers.
func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userKey{}, u)
}

func (v *verifier) authenticate(ctx context.Context, procedure, header string) (context.Context, error) {
	token, ok := bearerToken(header)
	if !ok {
		if slices.Contains(v.opts.PublicProcedures, procedure) {
			return ctx, nil
		}
		return nil, connect.NewError(connect.CodeUnauthenticated, "missing token")
	}
	user, err := v.verify(ctx, token)
	if err != nil {
		return nil, err
	}
	return WithUser(ctx, user), nil
}

var bearer = regexp.MustCompile(`(?i)^Bearer\s+(\S+)$`)

func bearerToken(header string) (string, bool) {
	m := bearer.FindStringSubmatch(header)
	if m == nil {
		return "", false
	}
	return m[1], true
}

type verifier struct {
	opts  Options
	url   string
	cache *jwk.Cache

	// Dois intervalos: a carga inicial não gasta a busca de uma troca de chave.
	mu           sync.Mutex
	lastLoad     time.Time
	lastRotation time.Time
}

func (v *verifier) verify(ctx context.Context, token string) (User, error) {
	set, err := v.keys(ctx)
	if err != nil {
		return User{}, connect.NewError(connect.CodeUnavailable, "could not verify token")
	}
	tok, err := v.parse(token, set)
	if err != nil && !errors.Is(err, jwt.ValidateError()) && v.refetch(ctx, &v.lastRotation) {
		// Assinatura com uma chave que não conhecemos: talvez o Zitadel
		// tenha trocado a chave. Busca de novo e tenta uma vez.
		if set, kerr := v.keys(ctx); kerr == nil {
			tok, err = v.parse(token, set)
		}
	}
	if err != nil {
		// Token inválido, vencido, de outro emissor: a culpa é de quem chamou.
		return User{}, connect.NewError(connect.CodeUnauthenticated, "invalid token")
	}
	sub, ok := tok.Subject()
	if !ok || sub == "" {
		return User{}, connect.NewError(connect.CodeUnauthenticated, "token without subject")
	}
	userID, err := id.ParseUserID(sub)
	if err != nil {
		return User{}, connect.NewError(connect.CodeUnauthenticated, "token subject is not a user id")
	}
	return User{ID: userID, Token: tok}, nil
}

func (v *verifier) parse(token string, set jwk.Set) (jwt.Token, error) {
	return jwt.ParseString(token,
		jwt.WithKeySet(set),
		jwt.WithValidate(true),
		jwt.WithIssuer(v.opts.Issuer),
		jwt.WithAudience(v.opts.Audience),
		jwt.WithAcceptableSkew(30*time.Second),
	)
}

// keys devolve as chaves; se o cache ainda não tem nenhuma, tenta buscar.
func (v *verifier) keys(ctx context.Context) (jwk.Set, error) {
	if v.cache == nil {
		return v.opts.Keys, nil
	}
	if set, err := v.cache.Lookup(ctx, v.url); err == nil {
		return set, nil
	}
	if !v.refetch(ctx, &v.lastLoad) {
		return nil, errors.New("JWKS not available")
	}
	return v.cache.Lookup(ctx, v.url)
}

// refetch busca o JWKS de novo, no máximo uma vez a cada refetchCooldown
// contado em last. Devolve true se buscou com sucesso.
func (v *verifier) refetch(ctx context.Context, last *time.Time) bool {
	if v.cache == nil {
		return false
	}
	v.mu.Lock()
	if time.Since(*last) < refetchCooldown {
		v.mu.Unlock()
		return false
	}
	*last = time.Now()
	v.mu.Unlock()
	_, err := v.cache.Refresh(ctx, v.url)
	return err == nil
}
