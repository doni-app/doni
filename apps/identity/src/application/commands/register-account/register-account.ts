import { UserId } from "@doni/service-kit-ts/ids";
import { ok, type Result } from "@doni/service-kit-ts/result";
import type { UseCase } from "@doni/service-kit-ts/use-case";
import { Account } from "../../../domain/account.js";
import { DisplayName } from "../../../domain/display-name.js";
import type { InvalidDisplayNameError } from "../../../domain/errors.js";
import type { AccountRepository } from "../../ports/account-repository.js";
import type { Clock } from "../../ports/clock.js";

export interface RegisterAccountInput {
	/** O `sub` do token de quem está logado. */
	userId: string;
	displayName: string;
}

export interface RegisterAccountOutput {
	userId: string;
	displayName: string;
}

/**
 * Cria a conta de quem acabou de entrar pelo Zitadel. O app chama depois
 * do primeiro login, quando o `GetMe` responde "não encontrado".
 *
 * Idempotente: se a conta já existe, devolve o perfil dela sem mudar nada
 * e sem outro `UserRegistered` (o app pode reenviar, ADR 0017).
 */
export class RegisterAccount
	implements
		UseCase<
			RegisterAccountInput,
			Result<RegisterAccountOutput, InvalidDisplayNameError>
		>
{
	constructor(
		private readonly accounts: AccountRepository,
		private readonly clock: Clock,
	) {}

	async execute(
		input: RegisterAccountInput,
	): Promise<Result<RegisterAccountOutput, InvalidDisplayNameError>> {
		const userId = UserId.from(input.userId);
		const existing = await this.accounts.get(userId);
		if (existing) return ok(toOutput(existing));

		const name = DisplayName.create(input.displayName);
		if (!name.ok) return name;

		const account = Account.register(userId, name.value, this.clock.now());
		await this.accounts.save(account);
		return ok(toOutput(account));
	}
}

function toOutput(account: Account): RegisterAccountOutput {
	return { userId: account.id.value, displayName: account.displayName.value };
}
