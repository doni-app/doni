// Esquema do banco do identity em Drizzle. É a fonte do `drizzle-kit
// export`, que o Atlas usa para gerar as migrações (ADR 0022): mudou aqui,
// rode `nx run identity:db:diff --name=<o_que_mudou>`.

import { pgTable, text, timestamp } from "drizzle-orm/pg-core";

// A tabela outbox é igual em todos os serviços (ADR 0020).
export { outbox } from "@doni/service-kit-ts/outbox";

export const accounts = pgTable("accounts", {
	/** O `sub` do Zitadel (ADR 0095). */
	userId: text("user_id").primaryKey(),
	displayName: text("display_name").notNull(),
	createdAt: timestamp("created_at", { withTimezone: true }).notNull(),
	updatedAt: timestamp("updated_at", { withTimezone: true }).notNull(),
});

export type AccountRow = typeof accounts.$inferSelect;
