// O organization inteiro, com o Postgres das migrações do Atlas: sobe, responde
// o health e desliga limpo. Precisa do Docker.

import { createService } from "@doni/service-kit-ts/nest";
import { startPostgres, type TestPostgres } from "@doni/service-kit-ts/testing";
import type { NestFastifyApplication } from "@nestjs/platform-fastify";
import { afterAll, beforeAll, expect, it } from "vitest";
import { organizationService } from "./organization.module.js";

let db: TestPostgres;
let app: NestFastifyApplication;

beforeAll(async () => {
	db = await startPostgres({
		migrations: new URL("../migrations", import.meta.url),
	});
	app = await createService(
		organizationService(
			{
				PORT: 0,
				LOG_LEVEL: "warn",
				DATABASE_URL: db.url,
				AUTH_ISSUER: "https://auth.doni.test",
				AUTH_AUDIENCE: "doni-project",
			},
			{ logDestination: { write: () => {} } },
		),
	);
}, 120_000);

afterAll(async () => {
	await app?.close();
	await db?.stop();
});

it.each(["/livez", "/readyz"])("responde %s", async (url) => {
	const res = await app.inject({ method: "GET", url });
	expect(res.statusCode).toBe(200);
});

it("aplica as migrações, com a outbox do kit", async () => {
	const { rows } = await db.pool.query("SELECT count(*)::int AS n FROM outbox");
	expect(rows[0].n).toBe(0);
});
