/**
 * Erros esperados como valor (ADR 0056).
 *
 * Um caso de uso devolve `Result<Saída, Erro>` em vez de lançar exceção
 * para regra de negócio. Exceção fica para o inesperado.
 */

export type Ok<T> = { readonly ok: true; readonly value: T };
export type Err<E> = { readonly ok: false; readonly error: E };
export type Result<T, E> = Ok<T> | Err<E>;

export function ok(): Ok<void>;
export function ok<T>(value: T): Ok<T>;
export function ok<T>(value?: T): Ok<T | undefined> {
	return { ok: true, value };
}

export function err<E>(error: E): Err<E> {
	return { ok: false, error };
}

/**
 * Os tipos de erro de domínio. Cada um vira um código do ConnectRPC
 * num lugar só, na entrada (tabela do ADR 0056).
 */
export type DomainErrorKind = "not_found" | "rule" | "permission_denied";

/**
 * Base dos erros de domínio. Cada serviço cria os seus:
 *
 * ```ts
 * export class CampaignNotFoundError extends NotFoundError {
 *   readonly code = "CAMPAIGN_NOT_FOUND";
 * }
 * ```
 *
 * `code` é estável e vai na resposta, para o app decidir a mensagem.
 * `message` é para quem lê o log; nunca leva dado pessoal (ADR 0081).
 */
export abstract class DomainError extends Error {
	abstract readonly kind: DomainErrorKind;
	abstract readonly code: string;

	constructor(message?: string) {
		super(message);
		this.name = new.target.name;
	}
}

/** O que foi pedido não existe. Vira `not_found`. */
export abstract class NotFoundError extends DomainError {
	readonly kind = "not_found";
}

/** Uma regra de negócio impede a ação. Vira `failed_precondition`. */
export abstract class RuleError extends DomainError {
	readonly kind = "rule";
}

/** Quem pediu não pode fazer isso. Vira `permission_denied`. */
export abstract class PermissionDeniedError extends DomainError {
	readonly kind = "permission_denied";
}
