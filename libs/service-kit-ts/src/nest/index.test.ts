import { create } from "@bufbuild/protobuf";
import {
	type Client,
	Code,
	ConnectError,
	createClient,
} from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-node";
import {
	GetMeResponseSchema,
	IdentityService,
	UpdateProfileResponseSchema,
} from "@doni/contracts/identity/v1";
import type { NestFastifyApplication } from "@nestjs/platform-fastify";
import { createLocalJWKSet, exportJWK, generateKeyPair, SignJWT } from "jose";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import { currentUser } from "../auth/index.js";
import { unwrap } from "../connect/index.js";
import type { Health } from "../health/index.js";
import { err, NotFoundError } from "../result/index.js";
import { createService, LOGGER } from "./index.js";

const issuer = "https://auth.doni.test";
const audience = "doni-project";

class ProfileNotFoundError extends NotFoundError {
	readonly code = "PROFILE_NOT_FOUND";
}

/** Um "caso de uso" injetado por token, como nos serviços (ADR 0057). */
const GREETING = Symbol("greeting");

let app: NestFastifyApplication;
let client: Client<typeof IdentityService>;
let token: string;
let dbUp = true;
const logs: Record<string, unknown>[] = [];

beforeAll(async () => {
	const { privateKey, publicKey } = await generateKeyPair("RS256");
	const keys = createLocalJWKSet({
		keys: [{ ...(await exportJWK(publicKey)), kid: "k1", alg: "RS256" }],
	});
	token = await new SignJWT({})
		.setProtectedHeader({ alg: "RS256", kid: "k1" })
		.setIssuer(issuer)
		.setAudience(audience)
		.setSubject("0193b0c6-7d2e-7c3a-9f10-2b5d8e4a1c00")
		.setExpirationTime("5m")
		.sign(privateKey);

	app = await createService({
		service: "kit-test",
		config: { PORT: 0, LOG_LEVEL: "info" },
		auth: { issuer, audience, keys },
		module: {
			providers: [
				{
					provide: GREETING,
					useFactory: (logger: { info(msg: string): void }) => {
						logger.info("greeting provider created");
						return "olá";
					},
					inject: [LOGGER],
				},
			],
		},
		routes: (router, nest) =>
			router.service(IdentityService, {
				getMe(_req, context) {
					const user = currentUser(context);
					return create(GetMeResponseSchema, {
						profile: {
							userId: user.id,
							displayName: nest.get<string>(GREETING),
						},
					});
				},
				updateProfile(req) {
					if (req.displayName === "boom")
						throw new Error("relation profiles does not exist");
					unwrap(err(new ProfileNotFoundError()));
					return create(UpdateProfileResponseSchema);
				},
			}),
		health: (health: Health) =>
			health.addCheck("postgres", async () => {
				if (!dbUp) throw new Error("down");
			}),
		logDestination: {
			write: (line: string) => void logs.push(JSON.parse(line)),
		},
	});
	await app.listen({ port: 0, host: "127.0.0.1" });
	const { port } = app.getHttpServer().address() as { port: number };

	client = createClient(
		IdentityService,
		createConnectTransport({
			baseUrl: `http://127.0.0.1:${port}`,
			httpVersion: "1.1",
		}),
	);
}, 30_000);

afterAll(async () => {
	await app?.close();
});

const auth = () => ({ headers: { authorization: `Bearer ${token}` } });

async function codeOf(promise: Promise<unknown>) {
	const error = await promise.catch((e: unknown) => e);
	return error instanceof ConnectError ? error.code : error;
}

describe("createService", () => {
	it("injeção por token funciona e o logger do kit é o pino", () => {
		const line = logs.find((l) => l.msg === "greeting provider created");
		expect(line).toMatchObject({ service: "kit-test", level: "info" });
	});

	it("RPC com token: o handler recebe o usuário", async () => {
		const res = await client.getMe({}, auth());
		expect(res.profile?.userId).toBe("0193b0c6-7d2e-7c3a-9f10-2b5d8e4a1c00");
		expect(res.profile?.displayName).toBe("olá");
	});

	it("RPC sem token: unauthenticated", async () => {
		expect(await codeOf(client.getMe({}))).toBe(Code.Unauthenticated);
	});

	it("protovalidate barra a entrada inválida antes do handler", async () => {
		expect(
			await codeOf(client.updateProfile({ displayName: "A" }, auth())),
		).toBe(Code.InvalidArgument);
	});

	it("erro de domínio vira o código certo", async () => {
		expect(
			await codeOf(client.updateProfile({ displayName: "Ana" }, auth())),
		).toBe(Code.NotFound);
	});

	it("exceção vira internal sem vazar a mensagem", async () => {
		const error = await client
			.updateProfile({ displayName: "boom" }, auth())
			.catch((e: unknown) => e as ConnectError);
		expect((error as ConnectError).code).toBe(Code.Internal);
		expect((error as ConnectError).message).not.toContain("profiles");
	});

	it("/livez e /readyz respondem; /readyz 503 se o banco cair", async () => {
		expect(
			(await app.inject({ method: "GET", url: "/livez" })).statusCode,
		).toBe(200);
		expect(
			(await app.inject({ method: "GET", url: "/readyz" })).statusCode,
		).toBe(200);
		dbUp = false;
		expect(
			(await app.inject({ method: "GET", url: "/readyz" })).statusCode,
		).toBe(503);
		dbUp = true;
	});
});
