import type { UserId } from "@doni/service-kit-ts/ids";
import type { DisplayName } from "./display-name.js";
import type { AccountEvent } from "./events.js";

/** O que o repositório guarda e lê de volta. */
export interface AccountSnapshot {
	userId: UserId;
	displayName: DisplayName;
	createdAt: Date;
	updatedAt: Date;
}

/**
 * A conta de uma pessoa no Doni. O id é o `sub` do Zitadel (ADR 0095): a
 * conta nasce depois do primeiro login, quando o app chama o
 * `RegisterAccount`.
 */
export class Account {
	private events: AccountEvent[] = [];

	private constructor(
		readonly id: UserId,
		private name: DisplayName,
		readonly createdAt: Date,
		private changedAt: Date,
		/** Ainda não gravada: o repositório insere em vez de atualizar. */
		readonly isNew: boolean,
	) {}

	/** Cria a conta e registra o `AccountRegistered` (ADR 0054). */
	static register(
		userId: UserId,
		displayName: DisplayName,
		now: Date,
	): Account {
		const account = new Account(userId, displayName, now, now, true);
		account.events.push({ type: "AccountRegistered", userId, occurredAt: now });
		return account;
	}

	/** Só para o repositório: sem regras e sem eventos. */
	static rehydrate(snapshot: AccountSnapshot): Account {
		return new Account(
			snapshot.userId,
			snapshot.displayName,
			snapshot.createdAt,
			snapshot.updatedAt,
			false,
		);
	}

	get displayName(): DisplayName {
		return this.name;
	}

	get updatedAt(): Date {
		return this.changedAt;
	}

	/** Troca o nome. Com o mesmo nome, não muda nada e devolve `false`. */
	rename(displayName: DisplayName, now: Date): boolean {
		if (displayName.equals(this.name)) return false;
		this.name = displayName;
		this.changedAt = now;
		this.events.push({
			type: "DisplayNameChanged",
			userId: this.id,
			occurredAt: now,
		});
		return true;
	}

	/** Devolve os eventos ainda não gravados e esvazia a lista. */
	pullEvents(): AccountEvent[] {
		const events = this.events;
		this.events = [];
		return events;
	}
}
