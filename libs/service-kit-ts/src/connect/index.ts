/**
 * Tradução de erros para o ConnectRPC, num lugar só (ADR 0056).
 *
 * | Erro de domínio         | Código Connect        |
 * | ----------------------- | --------------------- |
 * | `NotFoundError`         | `not_found`           |
 * | `RuleError`             | `failed_precondition` |
 * | `PermissionDeniedError` | `permission_denied`   |
 * | qualquer exceção        | `internal`, sem detalhes na resposta |
 *
 * A mensagem que sai é só o `code` estável do erro (por exemplo,
 * `CAMPAIGN_NOT_DRAFT`). O app escolhe o texto em PT-BR a partir dele.
 */

import { Code, ConnectError, type Interceptor } from "@connectrpc/connect";
import {
	DomainError,
	type DomainErrorKind,
	type Result,
} from "../result/index.js";

const CODES: Record<DomainErrorKind, Code> = {
	not_found: Code.NotFound,
	rule: Code.FailedPrecondition,
	permission_denied: Code.PermissionDenied,
};

export function toConnectError(error: DomainError): ConnectError {
	return new ConnectError(
		error.code,
		CODES[error.kind],
		undefined,
		undefined,
		error,
	);
}

/**
 * Devolve o valor ou lança o `ConnectError` certo. Para os handlers:
 *
 * ```ts
 * async updateProfile(req) {
 *   const output = unwrap(await this.updateProfile.execute(toInput(req)));
 *   return toResponse(output);
 * }
 * ```
 */
export function unwrap<T, E extends DomainError>(result: Result<T, E>): T {
	if (result.ok) return result.value;
	throw toConnectError(result.error);
}

export interface ErrorInterceptorLogger {
	error(fields: object, message: string): void;
}

/**
 * Pega qualquer exceção que não seja `ConnectError` e responde `internal`
 * com uma mensagem genérica. Sem ele, o Connect poria a mensagem da
 * exceção (que pode ter SQL, caminhos ou dados) na resposta.
 */
export function errorInterceptor(logger?: ErrorInterceptorLogger): Interceptor {
	return (next) => async (req) => {
		try {
			return await next(req);
		} catch (error) {
			if (error instanceof ConnectError) throw error;
			if (error instanceof DomainError) throw toConnectError(error);
			logger?.error(
				{ err: error, procedure: req.url },
				"unexpected error in RPC",
			);
			throw new ConnectError("internal error", Code.Internal);
		}
	};
}
