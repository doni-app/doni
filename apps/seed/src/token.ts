// Imprime o access token de uma conta local:  mise run token doador@doni.local
import { accounts, LOCAL_PASSWORD } from "./accounts.ts";
import { readLoginConfig } from "./cluster.ts";
import { login } from "./login.ts";

const email = process.argv[2];
if (!accounts.some((account) => account.email === email) || !email) {
	console.error(
		`Conta desconhecida: ${email ?? "(nenhuma)"}. Use uma destas: ${accounts.map((a) => a.email).join(", ")}`,
	);
	process.exit(1);
}
console.log(await login(await readLoginConfig(), email, LOCAL_PASSWORD));
