/**
 * Ajudantes para os testes de integração dos serviços (ADR 0036): um
 * Postgres de verdade, com as migrações do Atlas já aplicadas.
 *
 * ```ts
 * let db: TestPostgres;
 * beforeAll(async () => {
 *   db = await startPostgres({ migrations: new URL("../migrations", import.meta.url) });
 * });
 * afterAll(() => db.stop());
 * ```
 *
 * Os testes leem os `.sql` da pasta `migrations/` direto, em ordem, sem o
 * binário do Atlas. Só é preciso ter o Docker rodando.
 */

import { readdir, readFile } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { PostgreSqlContainer } from "@testcontainers/postgresql";
import { Pool } from "pg";

/** A mesma imagem dos testes do kit e do kit Go. */
export const POSTGRES_IMAGE = "postgres:18.7-alpine";

/** O que o `applyMigrations` precisa: o `Pool` ou um `Client` do `pg` servem. */
export interface SqlRunner {
	query(sql: string): Promise<unknown>;
}

/**
 * Aplica os arquivos `.sql` de uma pasta, em ordem de nome. O Atlas nomeia
 * as migrações pela data (`20261215184048_init.sql`), então a ordem do nome
 * é a ordem em que foram criadas. O `atlas.sum` fica de fora.
 *
 * Devolve os nomes aplicados.
 */
export async function applyMigrations(
	runner: SqlRunner,
	dir: string | URL,
): Promise<string[]> {
	const path = dir instanceof URL ? fileURLToPath(dir) : dir;
	const files = (await readdir(path)).filter((f) => f.endsWith(".sql")).sort();
	for (const file of files) {
		await runner.query(await readFile(join(path, file), "utf8"));
	}
	return files;
}

export interface TestPostgres {
	/** URL de conexão, para quem monta o próprio pool. */
	url: string;
	pool: Pool;
	stop(): Promise<void>;
}

export interface StartPostgresOptions {
	/** Pasta `migrations/` do serviço. Sem ela, o banco começa vazio. */
	migrations?: string | URL;
}

/** Sobe um Postgres num container e aplica as migrações. */
export async function startPostgres(
	options: StartPostgresOptions = {},
): Promise<TestPostgres> {
	const container = await new PostgreSqlContainer(POSTGRES_IMAGE).start();
	const url = container.getConnectionUri();
	const pool = new Pool({ connectionString: url });
	try {
		if (options.migrations) await applyMigrations(pool, options.migrations);
	} catch (error) {
		await pool.end();
		await container.stop();
		throw error;
	}
	return {
		url,
		pool,
		async stop() {
			await pool.end();
			await container.stop();
		},
	};
}
