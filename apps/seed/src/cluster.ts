// Lê do cluster local o que o login precisa. A trava do ADR 0086 mora aqui:
// o contexto é fixo, e o Zitadel tem de estar em *.localhost.
import { execFile } from "node:child_process";
import { promisify } from "node:util";

const CONTEXT = "kind-doni";

/** Borda do ambiente local (ADR 0084). */
export const API_URL = "http://api.doni.localhost";

export interface LoginConfig {
	issuer: string;
	/** Id do projeto Doni no Zitadel: o `aud` que os serviços conferem. */
	audience: string;
	clientId: string;
	/** Token do usuário de máquina `seed`, que só existe no Zitadel local. */
	seedToken: string;
}

/** Roda `kubectl get <kind> <name>` e devolve o `data`. */
export type ReadData = (
	kind: "configmap" | "secret",
	name: string,
) => Promise<Record<string, string>>;

const run = promisify(execFile);

const kubectlData: ReadData = async (kind, name) => {
	const args = ["--context", CONTEXT, "get", kind, name, "-n", "doni"];
	const { stdout } = await run("kubectl", [...args, "-o", "json"]);
	return JSON.parse(stdout).data ?? {};
};

export async function readLoginConfig(
	read: ReadData = kubectlData,
): Promise<LoginConfig> {
	const [auth, apps, seed] = await Promise.all([
		read("configmap", "auth"),
		read("configmap", "zitadel-apps"),
		read("secret", "zitadel-seed"),
	]);
	const issuer = required(auth, "AUTH_ISSUER");
	if (!new URL(issuer).hostname.endsWith(".localhost")) {
		throw new Error(
			`O seed só roda no ambiente local (*.localhost), e este Zitadel é ${issuer}.`,
		);
	}
	return {
		issuer,
		audience: required(auth, "AUTH_AUDIENCE"),
		clientId: required(apps, "APP_CLIENT_ID"),
		seedToken: Buffer.from(
			required(seed, "ZITADEL_SEED_TOKEN"),
			"base64",
		).toString("utf8"),
	};
}

function required(data: Record<string, string>, key: string): string {
	const value = data[key];
	if (!value) {
		throw new Error(`Falta ${key} no cluster. O zitadel-config já rodou?`);
	}
	return value;
}
