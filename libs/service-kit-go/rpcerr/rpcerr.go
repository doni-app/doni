// Package rpcerr traduz erros para o ConnectRPC, num lugar só (ADR 0056).
//
//	Erro                         Código Connect
//	domainerr.KindNotFound       not_found
//	domainerr.KindRule           failed_precondition
//	domainerr.KindPermissionDenied permission_denied
//	contexto cancelado/vencido   canceled / deadline_exceeded
//	qualquer outro               internal, sem detalhes na resposta
//
// A mensagem que sai é só o Code estável do erro (por exemplo,
// CAMPAIGN_NOT_DRAFT). O app escolhe o texto em PT-BR a partir dele.
//
// Com o ServerInterceptor no servidor, o handler só devolve o erro do caso de
// uso, sem traduzir nada:
//
//	out, err := h.accept.Execute(ctx, toInput(req))
//	if err != nil {
//		return nil, err
//	}
package rpcerr

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect/v2"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
)

// ToConnectError converte um erro de domínio. O erro original vai como causa
// (errors.Is continua funcionando no servidor), mas só o Code vai na resposta.
func ToConnectError(de *domainerr.Error) *connect.Error {
	return connect.NewError(codeOf(de.Kind), de.Code).WithCause(de)
}

func codeOf(kind domainerr.Kind) connect.Code {
	switch kind {
	case domainerr.KindNotFound:
		return connect.CodeNotFound
	case domainerr.KindRule:
		return connect.CodeFailedPrecondition
	case domainerr.KindPermissionDenied:
		return connect.CodePermissionDenied
	}
	return connect.CodeInternal
}

// Translate decide o erro que sai para quem chamou. Devolve nil para nil.
func Translate(ctx context.Context, err error, procedure string, logger *slog.Logger) error {
	if err == nil {
		return nil
	}
	// Um connect.Error criado aqui (o auth, o protovalidate, o handler) já
	// diz o que deve dizer. Um que veio de outro serviço (IsRemote) não: o
	// handler deveria ter traduzido, então ele segue como erro inesperado.
	if ce, ok := errors.AsType[*connect.Error](err); ok && !ce.IsRemote() {
		return ce
	}
	if de, ok := domainerr.As(err); ok {
		return ToConnectError(de)
	}
	if errors.Is(err, context.Canceled) {
		return connect.NewError(connect.CodeCanceled, "canceled").WithCause(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return connect.NewError(connect.CodeDeadlineExceeded, "deadline exceeded").WithCause(err)
	}
	// O connect-go v2 já não manda a mensagem de um erro qualquer, mas
	// mandaria o código unknown. Aqui ele vira internal e vai para o log.
	if logger != nil {
		logger.ErrorContext(ctx, "unexpected error in RPC", slog.Any("err", err), slog.String("procedure", procedure))
	}
	return connect.NewError(connect.CodeInternal, "internal error").WithCause(err)
}

// ServerInterceptor aplica o Translate a todo RPC que termina com erro,
// unário ou de streaming.
func ServerInterceptor(logger *slog.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			return Translate(ctx, next(ctx, spec, stream), spec.Procedure, logger)
		}
	}
}
