import { UserId } from "@doni/service-kit-ts/ids";
import { err, ok, type Result } from "@doni/service-kit-ts/result";
import type { UseCase } from "@doni/service-kit-ts/use-case";
import { DisplayName } from "../../../domain/display-name.js";
import {
	AccountNotFoundError,
	type InvalidDisplayNameError,
} from "../../../domain/errors.js";
import type { AccountRepository } from "../../ports/account-repository.js";
import type { Clock } from "../../ports/clock.js";

export interface UpdateProfileInput {
	/** O `sub` do token de quem está logado. */
	userId: string;
	displayName: string;
}

export interface UpdateProfileOutput {
	userId: string;
	displayName: string;
}

type UpdateProfileError = AccountNotFoundError | InvalidDisplayNameError;

/** Muda o nome de exibição. Com o mesmo nome, não grava nem publica nada. */
export class UpdateProfile
	implements
		UseCase<UpdateProfileInput, Result<UpdateProfileOutput, UpdateProfileError>>
{
	constructor(
		private readonly accounts: AccountRepository,
		private readonly clock: Clock,
	) {}

	async execute(
		input: UpdateProfileInput,
	): Promise<Result<UpdateProfileOutput, UpdateProfileError>> {
		const name = DisplayName.create(input.displayName);
		if (!name.ok) return name;

		const account = await this.accounts.get(UserId.from(input.userId));
		if (!account) return err(new AccountNotFoundError());

		if (account.rename(name.value, this.clock.now())) {
			await this.accounts.save(account);
		}
		return ok({
			userId: account.id.value,
			displayName: account.displayName.value,
		});
	}
}
