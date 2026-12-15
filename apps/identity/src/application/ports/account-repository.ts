import type { UserId } from "@doni/service-kit-ts/ids";
import type { Account } from "../../domain/account.js";

/** Escrita das contas (ADR 0055). */
export interface AccountRepository {
	get(userId: UserId): Promise<Account | undefined>;
	/**
	 * Grava a conta e os eventos dela na outbox, na mesma transação. Se
	 * uma conta nova já existir no banco (dois cadastros ao mesmo tempo),
	 * não grava nada: o outro pedido já publicou o `UserRegistered`.
	 */
	save(account: Account): Promise<void>;
}
