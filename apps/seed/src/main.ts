// Cria os dados de exemplo do ambiente local (ADR 0086):  mise run seed
// Rodar de novo não duplica nada. Cada serviço acrescenta a sua parte quando
// nasce, num arquivo ao lado deste. Datas futuras partem de um horário só,
// lido aqui no começo, quando houver a primeira.
import { createConnectTransport } from "@connectrpc/connect-node";
import { accounts, LOCAL_PASSWORD } from "./accounts.ts";
import { API_URL, readLoginConfig } from "./cluster.ts";
import { seedAccount } from "./identity.ts";
import { login } from "./login.ts";

const config = await readLoginConfig();
const transport = createConnectTransport({
	baseUrl: API_URL,
	httpVersion: "1.1",
});

for (const account of accounts) {
	const token = await login(config, account.email, LOCAL_PASSWORD);
	const result = await seedAccount(transport, token, account);
	console.log(
		`${account.email}: ${result === "created" ? "conta criada" : "já existia"}`,
	);
}
