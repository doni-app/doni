// Implementações em memória das portas, para testar os casos de uso sem
// banco (ADR 0046). Ficam fora do build (tsconfig.lib.json).

import type { UserId } from "@doni/service-kit-ts/ids";
import { Account } from "../../domain/account.js";
import type { AccountEvent } from "../../domain/events.js";
import type { AccountRepository } from "../ports/account-repository.js";
import type { Clock } from "../ports/clock.js";
import type { ProfileReader } from "../ports/profile-reader.js";

export class FixedClock implements Clock {
	constructor(public current: Date) {}
	now(): Date {
		return this.current;
	}
}

/** Guarda cópias, como um banco: mudar o objeto lido não muda o guardado. */
export class InMemoryAccounts implements AccountRepository {
	private readonly rows = new Map<string, Account>();
	/** Os eventos que iriam para a outbox, na ordem. */
	readonly published: AccountEvent[] = [];
	saves = 0;

	async get(userId: UserId): Promise<Account | undefined> {
		const row = this.rows.get(userId.value);
		return row ? copy(row) : undefined;
	}

	async save(account: Account): Promise<void> {
		this.saves++;
		if (account.isNew && this.rows.has(account.id.value)) return;
		this.published.push(...account.pullEvents());
		this.rows.set(account.id.value, copy(account));
	}

	/** O `ProfileReader`, pelos mesmos dados. */
	readonly profiles: ProfileReader = {
		get: async (userId) => {
			const row = this.rows.get(userId.value);
			return row
				? { userId: row.id.value, displayName: row.displayName.value }
				: undefined;
		},
	};
}

function copy(account: Account): Account {
	return Account.rehydrate({
		userId: account.id,
		displayName: account.displayName,
		createdAt: account.createdAt,
		updatedAt: account.updatedAt,
	});
}
