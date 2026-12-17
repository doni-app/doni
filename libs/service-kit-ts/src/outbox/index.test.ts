import { readFile } from "node:fs/promises";
import { create, fromBinary } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { UserRegisteredSchema } from "@doni/contracts/identity/v1";
import { context, propagation, trace } from "@opentelemetry/api";
import { AsyncLocalStorageContextManager } from "@opentelemetry/context-async-hooks";
import { W3CTraceContextPropagator } from "@opentelemetry/core";
import { TracerProvider } from "@opentelemetry/sdk-trace";
import {
	PostgreSqlContainer,
	type StartedPostgreSqlContainer,
} from "@testcontainers/postgresql";
import { drizzle } from "drizzle-orm/node-postgres";
import { getTableConfig } from "drizzle-orm/pg-core";
import { Pool } from "pg";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import { createOutbox, outbox } from "./index.js";

const events = createOutbox({ source: "identity", topic: "doni.identity.v1" });
// O `sub` do Zitadel (ADR 0095).
const userId = "293087340529958913";
const occurredAt = new Date("2026-12-14T15:00:00.000Z");

function userRegistered() {
	return events.row({
		schema: UserRegisteredSchema,
		message: create(UserRegisteredSchema, {
			userId,
			occurredAt: timestampFromDate(occurredAt),
		}),
		aggregateId: userId,
		occurredAt,
	});
}

describe("createOutbox().row", () => {
	it("monta a linha com o envelope CloudEvents e o corpo em Protobuf", () => {
		const row = userRegistered();

		expect(row).toMatchObject({
			topic: "doni.identity.v1",
			aggregateId: userId,
			type: "doni.identity.v1.UserRegistered",
			source: "identity",
			occurredAt,
			traceparent: null,
		});
		expect(row.id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-7/);
		expect(fromBinary(UserRegisteredSchema, row.payload).userId).toBe(userId);
	});

	it("leva o traceparent do span ativo", () => {
		propagation.setGlobalPropagator(new W3CTraceContextPropagator());
		context.setGlobalContextManager(
			new AsyncLocalStorageContextManager().enable(),
		);
		const tracer = new TracerProvider().getTracer("test");
		try {
			tracer.startActiveSpan("save", (span) => {
				const row = userRegistered();
				const { traceId, spanId } = span.spanContext();
				expect(row.traceparent).toBe(`00-${traceId}-${spanId}-01`);
				span.end();
			});
		} finally {
			propagation.disable();
			context.disable();
			trace.disable();
		}
	});
});

describe("tabela outbox no Postgres de verdade", () => {
	let container: StartedPostgreSqlContainer;
	let pool: Pool;

	beforeAll(async () => {
		container = await new PostgreSqlContainer("postgres:19.0-alpine").start();
		pool = new Pool({ connectionString: container.getConnectionUri() });
		const sql = await readFile(
			new URL("./schema.sql", import.meta.url),
			"utf8",
		);
		await pool.query(sql);
	}, 120_000);

	afterAll(async () => {
		await pool?.end();
		await container?.stop();
	});

	it("schema.sql e a tabela Drizzle têm as mesmas colunas", async () => {
		const { rows } = await pool.query<{
			column_name: string;
			is_nullable: string;
			udt_name: string;
		}>(
			`select column_name, is_nullable, udt_name from information_schema.columns
			 where table_name = 'outbox' order by column_name`,
		);
		const drizzleColumns = getTableConfig(outbox)
			.columns.map((c) => ({
				column_name: c.name,
				is_nullable: c.notNull ? "NO" : "YES",
				udt_name: c
					.getSQLType()
					.replace("timestamp with time zone", "timestamptz"),
			}))
			.sort((a, b) => a.column_name.localeCompare(b.column_name));

		expect(rows).toEqual(drizzleColumns);
	});

	it("grava e lê a linha pelo Drizzle, dentro de uma transação", async () => {
		const db = drizzle({ client: pool });
		const row = userRegistered();

		await db.transaction(async (tx) => {
			await tx.insert(outbox).values(row);
		});

		const [saved] = await db.select().from(outbox);
		// specversion não vem da linha: é o valor padrão da coluna.
		expect(saved).toEqual({
			...row,
			payload: Buffer.from(row.payload),
			specversion: "1.0",
		});
	});
});
