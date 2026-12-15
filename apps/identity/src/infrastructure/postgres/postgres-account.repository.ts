import type { UserId } from "@doni/service-kit-ts/ids";
import { outbox } from "@doni/service-kit-ts/outbox";
import { eq } from "drizzle-orm";
import type { AccountRepository } from "../../application/ports/account-repository.js";
import { Account } from "../../domain/account.js";
import { DisplayName } from "../../domain/display-name.js";
import type { Database } from "./database.js";
import { toOutboxRows } from "./integration-events.js";
import { type AccountRow, accounts } from "./schema.js";

export class PostgresAccountRepository implements AccountRepository {
	constructor(private readonly db: Database) {}

	async get(userId: UserId): Promise<Account | undefined> {
		const [row] = await this.db
			.select()
			.from(accounts)
			.where(eq(accounts.userId, userId.value));
		return row ? toAccount(row, userId) : undefined;
	}

	async save(account: Account): Promise<void> {
		const row = {
			userId: account.id.value,
			displayName: account.displayName.value,
			createdAt: account.createdAt,
			updatedAt: account.updatedAt,
		};
		await this.db.transaction(async (tx) => {
			if (account.isNew) {
				const inserted = await tx
					.insert(accounts)
					.values(row)
					.onConflictDoNothing()
					.returning({ userId: accounts.userId });
				// Outro pedido criou a mesma conta antes: ele já publicou o evento.
				if (inserted.length === 0) return;
			} else {
				await tx
					.update(accounts)
					.set({ displayName: row.displayName, updatedAt: row.updatedAt })
					.where(eq(accounts.userId, row.userId));
			}
			const rows = toOutboxRows(account.pullEvents());
			if (rows.length > 0) await tx.insert(outbox).values(rows);
		});
	}
}

function toAccount(row: AccountRow, userId: UserId): Account {
	return Account.rehydrate({
		userId,
		displayName: DisplayName.rehydrate(row.displayName),
		createdAt: row.createdAt,
		updatedAt: row.updatedAt,
	});
}
