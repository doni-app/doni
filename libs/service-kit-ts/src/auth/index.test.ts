import {
	Code,
	ConnectError,
	createContextValues,
	type HandlerContext,
	type StreamRequest,
	type UnaryRequest,
} from "@connectrpc/connect";
import { createLocalJWKSet, exportJWK, generateKeyPair, SignJWT } from "jose";
import { beforeAll, describe, expect, it } from "vitest";
import { authInterceptor, currentUser, maybeCurrentUser } from "./index.js";

const issuer = "https://auth.doni.test";
const audience = "doni-project";

let sign: (
	claims?: Record<string, unknown>,
	opts?: { iss?: string; exp?: string; sub?: string },
) => Promise<string>;
let keys: ReturnType<typeof createLocalJWKSet>;

beforeAll(async () => {
	const { privateKey, publicKey } = await generateKeyPair("RS256");
	keys = createLocalJWKSet({
		keys: [{ ...(await exportJWK(publicKey)), kid: "k1", alg: "RS256" }],
	});
	sign = (claims = {}, opts = {}) =>
		new SignJWT({ ...claims })
			.setProtectedHeader({ alg: "RS256", kid: "k1" })
			.setIssuer(opts.iss ?? issuer)
			.setAudience(audience)
			.setSubject(opts.sub ?? "293087340529958913")
			.setIssuedAt()
			.setExpirationTime(opts.exp ?? "5m")
			.sign(privateKey);
});

function request(authorization?: string, method = "GetMe") {
	const header = new Headers();
	if (authorization) header.set("authorization", authorization);
	return {
		service: { typeName: "doni.identity.v1.IdentityService" },
		method: { name: method },
		header,
		contextValues: createContextValues(),
	} as unknown as UnaryRequest;
}

/** Roda o interceptor e devolve o usuário que o handler veria. */
async function run(req: UnaryRequest, publicProcedures: string[] = []) {
	let seen: ReturnType<typeof maybeCurrentUser>;
	const next = async (r: UnaryRequest | StreamRequest) => {
		seen = maybeCurrentUser({ values: r.contextValues } as HandlerContext);
		return {} as never;
	};
	await authInterceptor({ issuer, audience, keys, publicProcedures })(next)(
		req,
	);
	return seen;
}

async function codeOf(promise: Promise<unknown>) {
	const error = await promise.catch((e: unknown) => e);
	return error instanceof ConnectError ? error.code : error;
}

describe("authInterceptor", () => {
	it("token válido: o handler recebe o usuário", async () => {
		const user = await run(
			request(`Bearer ${await sign({ locale: "pt-BR" })}`),
		);
		expect(user?.id.value).toBe("293087340529958913");
		expect(user?.claims.locale).toBe("pt-BR");
	});

	it("sub que não é id do Zitadel: unauthenticated", async () => {
		const token = await sign(
			{},
			{ sub: "0193b0c6-7d2e-7c3a-9f10-2b5d8e4a1c00" },
		);
		expect(await codeOf(run(request(`Bearer ${token}`)))).toBe(
			Code.Unauthenticated,
		);
	});

	it("sem token: unauthenticated", async () => {
		expect(await codeOf(run(request()))).toBe(Code.Unauthenticated);
	});

	it("sem token num procedimento público: passa, sem usuário", async () => {
		const user = await run(request(undefined, "GetMe"), [
			"/doni.identity.v1.IdentityService/GetMe",
		]);
		expect(user).toBeUndefined();
	});

	it.each([
		["vencido", () => sign({}, { exp: "-1m" })],
		["de outro emissor", () => sign({}, { iss: "https://evil.test" })],
		["lixo", async () => "abc.def.ghi"],
	])("token %s: unauthenticated", async (_, make) => {
		expect(await codeOf(run(request(`Bearer ${await make()}`)))).toBe(
			Code.Unauthenticated,
		);
	});

	it("JWKS fora do ar: unavailable, não é culpa de quem chamou", async () => {
		const interceptor = authInterceptor({
			issuer,
			audience,
			jwksUrl: "http://127.0.0.1:9/keys",
		});
		const req = request(`Bearer ${await sign()}`);
		expect(await codeOf(interceptor(async () => ({}) as never)(req))).toBe(
			Code.Unavailable,
		);
	});
});

describe("currentUser", () => {
	it("lança unauthenticated se não houver usuário", () => {
		const context = { values: createContextValues() } as HandlerContext;
		expect(() => currentUser(context)).toThrow(
			expect.objectContaining({ code: Code.Unauthenticated }),
		);
	});
});
