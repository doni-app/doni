import { mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { applyMigrations, startPostgres } from "./index.js";

async function migrationsDir(files: Record<string, string>) {
	const dir = await mkdtemp(join(tmpdir(), "doni-migrations-"));
	for (const [name, sql] of Object.entries(files)) {
		await writeFile(join(dir, name), sql);
	}
	return dir;
}

describe("applyMigrations", () => {
	it("aplica os .sql em ordem de nome e ignora o atlas.sum", async () => {
		const dir = await migrationsDir({
			"20261215000002_b.sql": "second",
			"20261215000001_a.sql": "first",
			"atlas.sum": "h1:…",
		});
		const ran: string[] = [];

		const applied = await applyMigrations(
			{ query: async (sql) => ran.push(sql) },
			dir,
		);

		expect(ran).toEqual(["first", "second"]);
		expect(applied).toEqual(["20261215000001_a.sql", "20261215000002_b.sql"]);
	});
});

describe("startPostgres", () => {
	it("sobe o Postgres 19 com as migrações aplicadas", async () => {
		const dir = await migrationsDir({
			"20261215000001_init.sql":
				"CREATE TABLE accounts (user_id text PRIMARY KEY);\nCREATE INDEX accounts_idx ON accounts (user_id);",
		});
		const db = await startPostgres({ migrations: dir });
		try {
			const version = await db.pool.query<{ server_version: string }>(
				"show server_version",
			);
			expect(version.rows[0]?.server_version).toMatch(/^19\./);
			const tables = await db.pool.query(
				"select 1 from information_schema.tables where table_name = 'accounts'",
			);
			expect(tables.rowCount).toBe(1);
		} finally {
			await db.stop();
		}
		// Na primeira vez, baixa a imagem.
	}, 120_000);
});
