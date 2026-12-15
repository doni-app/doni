// Teste de integração do identity inteiro: RPC → caso de uso → Postgres de
// verdade (com as migrações do Atlas) → outbox. Precisa do Docker.

import { fromBinary } from "@bufbuild/protobuf";
import { ViolationsSchema } from "@bufbuild/protovalidate/gen/buf/validate/validate_pb.js";
import {
	type Client,
	Code,
	ConnectError,
	createClient,
} from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-node";
import {
	IdentityService,
	ProfileUpdatedSchema,
	UserRegisteredSchema,
} from "@doni/contracts/identity/v1";
import { messageFor } from "@doni/contracts/validation";
import { createService } from "@doni/service-kit-ts/nest";
import { startPostgres, type TestPostgres } from "@doni/service-kit-ts/testing";
import type { NestFastifyApplication } from "@nestjs/platform-fastify";
import { createLocalJWKSet, exportJWK, generateKeyPair, SignJWT } from "jose";
import { afterAll, beforeAll, beforeEach, describe, expect, it } from "vitest";
import { identityService, POOL } from "../../identity.module.js";

const issuer = "https://auth.doni.test";
const audience = "doni-project";
const ana = "345377791925026818";

let db: TestPostgres;
let app: NestFastifyApplication;
let client: Client<typeof IdentityService>;
let baseUrl: string;
let sign: (sub: string) => Promise<string>;

beforeAll(async () => {
	db = await startPostgres({
		migrations: new URL("../../../migrations", import.meta.url),
	});

	const { privateKey, publicKey } = await generateKeyPair("RS256");
	const keys = createLocalJWKSet({
		keys: [{ ...(await exportJWK(publicKey)), kid: "k1", alg: "RS256" }],
	});
	sign = (sub) =>
		new SignJWT({})
			.setProtectedHeader({ alg: "RS256", kid: "k1" })
			.setIssuer(issuer)
			.setAudience(audience)
			.setSubject(sub)
			.setExpirationTime("5m")
			.sign(privateKey);

	app = await createService(
		identityService(
			{
				PORT: 0,
				LOG_LEVEL: "warn",
				DATABASE_URL: db.url,
				AUTH_ISSUER: issuer,
				AUTH_AUDIENCE: audience,
			},
			{ auth: { keys }, logDestination: { write: () => {} } },
		),
	);
	await app.listen({ port: 0, host: "127.0.0.1" });
	const { port } = app.getHttpServer().address() as { port: number };
	baseUrl = `http://127.0.0.1:${port}`;
	client = createClient(
		IdentityService,
		createConnectTransport({ baseUrl, httpVersion: "1.1" }),
	);
}, 120_000);

afterAll(async () => {
	await app?.close();
	await db?.stop();
});

beforeEach(async () => {
	await db.pool.query("truncate accounts, outbox");
});

async function as(sub: string) {
	return { headers: { authorization: `Bearer ${await sign(sub)}` } };
}

async function failure(promise: Promise<unknown>) {
	const error = await promise.catch((e: unknown) => e);
	if (!(error instanceof ConnectError)) throw new Error("expected an error");
	return error;
}

async function outboxRows() {
	const { rows } = await db.pool.query<{
		aggregate_id: string;
		type: string;
		source: string;
		topic: string;
		payload: Buffer;
	}>(
		"select aggregate_id, type, source, topic, payload from outbox order by id",
	);
	return rows;
}

describe("IdentityService", () => {
	it("GetMe sem conta: not_found ACCOUNT_NOT_FOUND", async () => {
		const error = await failure(client.getMe({}, await as(ana)));

		expect(error.code).toBe(Code.NotFound);
		expect(error.rawMessage).toBe("ACCOUNT_NOT_FOUND");
	});

	it("RegisterAccount cria a conta e grava o UserRegistered na outbox", async () => {
		const res = await client.registerAccount(
			{ displayName: " Ana " },
			await as(ana),
		);

		expect(res.profile).toMatchObject({ userId: ana, displayName: "Ana" });
		const me = await client.getMe({}, await as(ana));
		expect(me.profile).toMatchObject({ userId: ana, displayName: "Ana" });

		const [row, ...rest] = await outboxRows();
		expect(rest).toEqual([]);
		expect(row).toMatchObject({
			aggregate_id: ana,
			type: "doni.identity.v1.UserRegistered",
			source: "identity",
			topic: "doni.identity.v1",
		});
		const event = fromBinary(UserRegisteredSchema, row?.payload ?? Buffer.of());
		expect(event.userId).toBe(ana);
	});

	it("RegisterAccount de novo devolve a mesma conta, sem outro evento", async () => {
		await client.registerAccount({ displayName: "Ana" }, await as(ana));

		const again = await client.registerAccount(
			{ displayName: "Outro Nome" },
			await as(ana),
		);

		expect(again.profile?.displayName).toBe("Ana");
		expect(await outboxRows()).toHaveLength(1);
	});

	it("dois RegisterAccount ao mesmo tempo geram um evento só", async () => {
		const headers = await as(ana);
		await Promise.all([
			client.registerAccount({ displayName: "Ana" }, headers),
			client.registerAccount({ displayName: "Ana" }, headers),
		]);

		expect(await outboxRows()).toHaveLength(1);
	});

	it("UpdateProfile troca o nome e grava o ProfileUpdated; o mesmo nome não grava nada", async () => {
		await client.registerAccount({ displayName: "Ana" }, await as(ana));

		const res = await client.updateProfile(
			{ displayName: "Ana Souza" },
			await as(ana),
		);
		await client.updateProfile({ displayName: "Ana Souza" }, await as(ana));

		expect(res.profile?.displayName).toBe("Ana Souza");
		const rows = await outboxRows();
		expect(rows.map((r) => r.type)).toEqual([
			"doni.identity.v1.UserRegistered",
			"doni.identity.v1.ProfileUpdated",
		]);
		const event = fromBinary(
			ProfileUpdatedSchema,
			rows[1]?.payload ?? Buffer.of(),
		);
		expect(event.userId).toBe(ana);
	});

	it("UpdateProfile sem conta: not_found", async () => {
		const error = await failure(
			client.updateProfile({ displayName: "Ana" }, await as(ana)),
		);
		expect(error.code).toBe(Code.NotFound);
	});

	it("nome curto: invalid_argument com a mensagem do contrato em PT-BR", async () => {
		const error = await failure(
			client.registerAccount({ displayName: "A" }, await as(ana)),
		);

		expect(error.code).toBe(Code.InvalidArgument);
		const [details] = error.findDetails(ViolationsSchema);
		const [violation] = details?.violations ?? [];
		expect(violation && messageFor(violation)).toBe(
			"O nome precisa ter entre 2 e 80 letras.",
		);
		expect(await outboxRows()).toEqual([]);
	});

	it("sem token: unauthenticated", async () => {
		const error = await failure(client.getMe({}));
		expect(error.code).toBe(Code.Unauthenticated);
	});

	it("/readyz confere o Postgres", async () => {
		const res = await fetch(`${baseUrl}/readyz`);
		expect(res.status).toBe(200);
		expect(await res.json()).toMatchObject({ checks: { postgres: "ok" } });
	});

	it("fecha o pool do Postgres quando o serviço desliga", async () => {
		const other = await createService(
			identityService(
				{
					PORT: 0,
					LOG_LEVEL: "warn",
					DATABASE_URL: db.url,
					AUTH_ISSUER: issuer,
					AUTH_AUDIENCE: audience,
				},
				{ logDestination: { write: () => {} } },
			),
		);
		const pool = other.get<{ ended: boolean }>(POOL);

		await other.close();

		expect(pool.ended).toBe(true);
	});
});
