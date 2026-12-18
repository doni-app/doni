import { createHash } from "node:crypto";
import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { text } from "node:stream/consumers";
import { afterEach, describe, expect, it } from "vitest";
import { login } from "./login.ts";

let server: Server | undefined;
afterEach(() => server?.close());

/** Um Zitadel de mentira que confere a senha, o token do seed e o PKCE. */
async function fakeZitadel(): Promise<string> {
	let challenge = "";
	server = createServer(async (request, response) => {
		const url = new URL(request.url ?? "/", "http://zitadel");
		const body = await text(request);
		const json = (status: number, value: unknown) =>
			response.writeHead(status).end(JSON.stringify(value));
		const seed = request.headers.authorization === "Bearer pat";
		if (url.pathname === "/oauth/v2/authorize") {
			challenge = url.searchParams.get("code_challenge") ?? "";
			response.writeHead(302, { location: "/login?authRequest=V2_1" }).end();
		} else if (url.pathname === "/v2/sessions" && seed) {
			const ok = JSON.parse(body).checks.password.password === "certa";
			if (ok) json(201, { sessionId: "s", sessionToken: "st" });
			else json(400, { message: "Password is invalid" });
		} else if (url.pathname === "/v2/oidc/auth_requests/V2_1" && seed) {
			expect(JSON.parse(body)).toEqual({
				session: { sessionId: "s", sessionToken: "st" },
			});
			json(200, { callbackUrl: "doni://auth/callback?code=c1" });
		} else if (url.pathname === "/oauth/v2/token") {
			const form = new URLSearchParams(body);
			const verifier = form.get("code_verifier") ?? "";
			const sent = createHash("sha256").update(verifier).digest("base64url");
			if (form.get("code") === "c1" && sent === challenge)
				json(200, { access_token: "token" });
			else json(400, { error: "invalid_grant" });
		} else json(403, { message: "negado" });
	});
	await new Promise<void>((done) => server?.listen(0, "127.0.0.1", done));
	return `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
}

describe("login", () => {
	it("troca usuário e senha por um access token, com PKCE", async () => {
		const issuer = await fakeZitadel();
		const config = { issuer, audience: "p", clientId: "a", seedToken: "pat" };

		expect(await login(config, "doador@doni.local", "certa")).toBe("token");
	});

	it("mostra a resposta do Zitadel quando a senha está errada", async () => {
		const issuer = await fakeZitadel();
		const config = { issuer, audience: "p", clientId: "a", seedToken: "pat" };

		await expect(login(config, "doador@doni.local", "errada")).rejects.toThrow(
			"/v2/sessions respondeu HTTP 400: ",
		);
	});
});
