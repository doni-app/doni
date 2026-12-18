// Entra como uma conta local, sem navegador. É o mesmo login do app (código +
// PKCE); só a tela de senha é trocada pela API de sessões do Zitadel, que o
// usuário de máquina `seed` pode usar (papel IAM_LOGIN_CLIENT).
import { createHash, randomBytes } from "node:crypto";
import type { LoginConfig } from "./cluster.ts";

const REDIRECT_URI = "doni://auth/callback";

/** Devolve um access token da conta, igual ao que o app recebe. */
export async function login(
	config: LoginConfig,
	email: string,
	password: string,
): Promise<string> {
	const verifier = randomBytes(32).toString("base64url");
	const authRequest = await startAuthRequest(config, verifier);
	const session = await post(config, "/v2/sessions", {
		checks: { user: { loginName: email }, password: { password } },
	});
	const { callbackUrl } = await post(
		config,
		`/v2/oidc/auth_requests/${encodeURIComponent(authRequest)}`,
		{
			session: {
				sessionId: session.sessionId,
				sessionToken: session.sessionToken,
			},
		},
	);
	const code = new URL(String(callbackUrl)).searchParams.get("code");
	if (!code) {
		throw new Error("O Zitadel não devolveu o código do login.");
	}
	return exchangeCode(config, code, verifier);
}

async function startAuthRequest(
	config: LoginConfig,
	verifier: string,
): Promise<string> {
	const url = new URL("/oauth/v2/authorize", config.issuer);
	url.search = new URLSearchParams({
		client_id: config.clientId,
		redirect_uri: REDIRECT_URI,
		response_type: "code",
		scope: `openid profile email urn:zitadel:iam:org:project:id:${config.audience}:aud`,
		code_challenge: createHash("sha256").update(verifier).digest("base64url"),
		code_challenge_method: "S256",
	}).toString();
	const response = await fetch(url, { redirect: "manual" });
	const location = response.headers.get("location");
	const id =
		location &&
		new URL(location, config.issuer).searchParams.get("authRequest");
	if (!id) {
		throw new Error(
			`O Zitadel não começou o login (HTTP ${response.status}): ${location ?? (await response.text())}`,
		);
	}
	return id;
}

async function exchangeCode(
	config: LoginConfig,
	code: string,
	verifier: string,
): Promise<string> {
	const response = await fetch(new URL("/oauth/v2/token", config.issuer), {
		method: "POST",
		body: new URLSearchParams({
			grant_type: "authorization_code",
			code,
			redirect_uri: REDIRECT_URI,
			client_id: config.clientId,
			code_verifier: verifier,
		}),
	});
	const body = await readJson(response);
	return String(body.access_token);
}

async function post(
	config: LoginConfig,
	path: string,
	body: unknown,
): Promise<Record<string, unknown>> {
	const response = await fetch(new URL(path, config.issuer), {
		method: "POST",
		headers: {
			authorization: `Bearer ${config.seedToken}`,
			"content-type": "application/json",
		},
		body: JSON.stringify(body),
	});
	return readJson(response);
}

async function readJson(response: Response): Promise<Record<string, unknown>> {
	const text = await response.text();
	if (!response.ok) {
		const path = new URL(response.url).pathname;
		throw new Error(`${path} respondeu HTTP ${response.status}: ${text}`);
	}
	return JSON.parse(text);
}
