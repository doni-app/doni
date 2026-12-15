import { UserId } from "@doni/service-kit-ts/ids";
import { err, ok, type Result } from "@doni/service-kit-ts/result";
import type { UseCase } from "@doni/service-kit-ts/use-case";
import { AccountNotFoundError } from "../../../domain/errors.js";
import type { ProfileReader, ProfileView } from "../../ports/profile-reader.js";

export interface GetMeInput {
	/** O `sub` do token de quem está logado. */
	userId: string;
}

export type GetMeOutput = ProfileView;

/** O perfil de quem está logado. Sem conta, `AccountNotFoundError`. */
export class GetMe
	implements UseCase<GetMeInput, Result<GetMeOutput, AccountNotFoundError>>
{
	constructor(private readonly profiles: ProfileReader) {}

	async execute(
		input: GetMeInput,
	): Promise<Result<GetMeOutput, AccountNotFoundError>> {
		const profile = await this.profiles.get(UserId.from(input.userId));
		return profile ? ok(profile) : err(new AccountNotFoundError());
	}
}
