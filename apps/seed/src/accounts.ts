// As contas locais (ADR 0087). Quem cria é o OpenTofu, em
// infra/zitadel/tofu/module/local_accounts.tf: os e-mails e nomes são de lá.
export interface LocalAccount {
	email: string;
	displayName: string;
}

export const LOCAL_PASSWORD = "Doni@1234";

export const accounts: readonly LocalAccount[] = [
	{ email: "admin@doni.local", displayName: "Admin Doni" },
	{ email: "doador@doni.local", displayName: "Doador Exemplo" },
	{ email: "entidade@doni.local", displayName: "Colaboradora Marcelândia" },
	{ email: "entidade2@doni.local", displayName: "Colaborador Sinop" },
];
