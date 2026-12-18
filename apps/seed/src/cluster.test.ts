import { describe, expect, it } from "vitest";
import { type ReadData, readLoginConfig } from "./cluster.ts";

function cluster(issuer: string): ReadData {
	const data: Record<string, Record<string, string>> = {
		auth: { AUTH_ISSUER: issuer, AUTH_AUDIENCE: "projeto" },
		"zitadel-apps": { APP_CLIENT_ID: "app" },
		"zitadel-seed": { ZITADEL_SEED_TOKEN: btoa("segredo") },
	};
	return async (_kind, name) => data[name] ?? {};
}

describe("readLoginConfig", () => {
	it("lê os ConfigMaps e decodifica o Secret", async () => {
		expect(
			await readLoginConfig(cluster("http://auth.doni.localhost")),
		).toEqual({
			issuer: "http://auth.doni.localhost",
			audience: "projeto",
			clientId: "app",
			seedToken: "segredo",
		});
	});

	it.each(["https://auth.doni.org.br", "https://auth.localhost.example.com"])(
		"recusa um Zitadel fora do ambiente local: %s",
		async (issuer) => {
			await expect(readLoginConfig(cluster(issuer))).rejects.toThrow(
				"só roda no ambiente local",
			);
		},
	);

	it("diz o que falta quando o Zitadel ainda não foi configurado", async () => {
		await expect(readLoginConfig(async () => ({}))).rejects.toThrow(
			"Falta AUTH_ISSUER",
		);
	});
});
