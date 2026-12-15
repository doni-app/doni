// Package domainerr tem os erros de domínio (ADR 0056).
//
// Em Go, o erro já é um valor: o caso de uso devolve (saída, error). O que
// este pacote acrescenta é o Kind, que diz que código do ConnectRPC o erro
// vira na entrada (pacote rpcerr), e o Code estável que vai na resposta.
//
// Cada serviço declara os seus erros uma vez, como variáveis:
//
//	var ErrDonationNotPending = domainerr.Rule("DONATION_NOT_PENDING")
//
//	if d.status != pending {
//		return ErrDonationNotPending
//	}
//
// e confere com errors.Is, mesmo que alguém tenha embrulhado o erro com
// fmt.Errorf("…: %w", err):
//
//	require.ErrorIs(t, err, donation.ErrDonationNotPending)
package domainerr

import "errors"

// Kind é o tipo do erro de domínio. Cada um vira um código do ConnectRPC.
type Kind string

const (
	// KindNotFound: o que foi pedido não existe. Vira not_found.
	KindNotFound Kind = "not_found"
	// KindRule: uma regra de negócio impede a ação. Vira failed_precondition.
	KindRule Kind = "rule"
	// KindPermissionDenied: quem pediu não pode fazer isso. Vira permission_denied.
	KindPermissionDenied Kind = "permission_denied"
)

// Error é um erro de domínio. Use os construtores NotFound, Rule e
// PermissionDenied numa variável de pacote; cada variável é um erro diferente
// para o errors.Is, mesmo que dois códigos sejam iguais.
type Error struct {
	// Kind decide o código do ConnectRPC.
	Kind Kind
	// Code é estável e vai na resposta, para o app escolher a mensagem em
	// PT-BR. Nunca leva dado pessoal (ADR 0081).
	Code string
}

func (e *Error) Error() string { return e.Code }

// NotFound cria um erro "não encontrado".
func NotFound(code string) *Error { return &Error{Kind: KindNotFound, Code: code} }

// Rule cria um erro de regra de negócio.
func Rule(code string) *Error { return &Error{Kind: KindRule, Code: code} }

// PermissionDenied cria um erro de permissão.
func PermissionDenied(code string) *Error {
	return &Error{Kind: KindPermissionDenied, Code: code}
}

// As devolve o erro de domínio dentro de err, se houver.
func As(err error) (*Error, bool) {
	var de *Error
	if errors.As(err, &de) {
		return de, true
	}
	return nil, false
}
