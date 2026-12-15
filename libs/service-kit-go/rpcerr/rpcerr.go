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
// Com o ErrorInterceptor no servidor, o handler só devolve o erro do caso de
// uso, sem traduzir nada:
//
//	out, err := h.accept.Execute(ctx, toInput(req.Msg))
//	if err != nil {
//		return nil, err
//	}
package rpcerr

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
)

// ToConnectError converte um erro de domínio. O erro original fica dentro
// (errors.Is continua funcionando), mas não vai para a resposta.
func ToConnectError(de *domainerr.Error) *connect.Error {
	return connect.NewError(codeOf(de.Kind), de)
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
	if ce := new(connect.Error); errors.As(err, &ce) {
		return err
	}
	if de, ok := domainerr.As(err); ok {
		return ToConnectError(de)
	}
	if errors.Is(err, context.Canceled) {
		return connect.NewError(connect.CodeCanceled, errors.New("canceled"))
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return connect.NewError(connect.CodeDeadlineExceeded, errors.New("deadline exceeded"))
	}
	// Sem isto, o Connect poria a mensagem do erro (que pode ter SQL,
	// caminhos ou dados) na resposta.
	if logger != nil {
		logger.ErrorContext(ctx, "unexpected error in RPC", slog.Any("err", err), slog.String("procedure", procedure))
	}
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

// ErrorInterceptor aplica o Translate a toda resposta com erro.
func ErrorInterceptor(logger *slog.Logger) connect.Interceptor {
	return &errorInterceptor{logger: logger}
}

type errorInterceptor struct{ logger *slog.Logger }

func (i *errorInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		res, err := next(ctx, req)
		if err != nil {
			return nil, Translate(ctx, err, req.Spec().Procedure, i.logger)
		}
		return res, nil
	}
}

func (i *errorInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (i *errorInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		return Translate(ctx, next(ctx, conn), conn.Spec().Procedure, i.logger)
	}
}
