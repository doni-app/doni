// A parte do identity no seed: uma conta no Doni para cada conta local.
import {
	Code,
	ConnectError,
	createClient,
	type Transport,
} from "@connectrpc/connect";
import { IdentityService } from "@doni/contracts/identity/v1";
import type { LocalAccount } from "./accounts.ts";

/** Cria a conta se ela ainda não existe. Não mexe no perfil de quem já tem. */
export async function seedAccount(
	transport: Transport,
	token: string,
	account: LocalAccount,
): Promise<"created" | "existing"> {
	const identity = createClient(IdentityService, transport);
	const options = { headers: { authorization: `Bearer ${token}` } };
	try {
		await identity.getMe({}, options);
		return "existing";
	} catch (error) {
		if (ConnectError.from(error).code !== Code.NotFound) throw error;
	}
	await identity.registerAccount({ displayName: account.displayName }, options);
	return "created";
}
