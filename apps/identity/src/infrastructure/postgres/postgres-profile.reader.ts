import type { UserId } from "@doni/service-kit-ts/ids";
import { eq } from "drizzle-orm";
import type {
	ProfileReader,
	ProfileView,
} from "../../application/ports/profile-reader.js";
import type { Database } from "./database.js";
import { accounts } from "./schema.js";

/** Leitura direta em SQL, sem o agregado (ADR 0047). */
export class PostgresProfileReader implements ProfileReader {
	constructor(private readonly db: Database) {}

	async get(userId: UserId): Promise<ProfileView | undefined> {
		const [row] = await this.db
			.select({
				userId: accounts.userId,
				displayName: accounts.displayName,
			})
			.from(accounts)
			.where(eq(accounts.userId, userId.value));
		return row;
	}
}
