import { create } from "@bufbuild/protobuf";
import type { HandlerContext, ServiceImpl } from "@connectrpc/connect";
import {
	GetMeResponseSchema,
	type IdentityService,
	RegisterAccountResponseSchema,
	UpdateProfileResponseSchema,
} from "@doni/contracts/identity/v1";
import { currentUser } from "@doni/service-kit-ts/auth";
import { unwrap } from "@doni/service-kit-ts/connect";
import type { Result } from "@doni/service-kit-ts/result";
import type { UseCase } from "@doni/service-kit-ts/use-case";
import type {
	RegisterAccountInput,
	RegisterAccountOutput,
} from "../../application/commands/register-account/register-account.js";
import type {
	UpdateProfileInput,
	UpdateProfileOutput,
} from "../../application/commands/update-profile/update-profile.js";
import type {
	GetMeInput,
	GetMeOutput,
} from "../../application/queries/get-me/get-me.js";
import type {
	AccountNotFoundError,
	InvalidDisplayNameError,
} from "../../domain/errors.js";

export interface IdentityUseCases {
	registerAccount: UseCase<
		RegisterAccountInput,
		Result<RegisterAccountOutput, InvalidDisplayNameError>
	>;
	updateProfile: UseCase<
		UpdateProfileInput,
		Result<UpdateProfileOutput, AccountNotFoundError | InvalidDisplayNameError>
	>;
	getMe: UseCase<GetMeInput, Result<GetMeOutput, AccountNotFoundError>>;
}

/**
 * Entrada ConnectRPC do `IdentityService`. Só traduz: pedido → caso de uso
 * → resposta. O contrato já foi validado pelo protovalidate, e o erro de
 * domínio vira código pelo `unwrap` (ADR 0056).
 */
export class IdentityHandler implements ServiceImpl<typeof IdentityService> {
	constructor(private readonly useCases: IdentityUseCases) {}

	async registerAccount(req: { displayName: string }, context: HandlerContext) {
		const profile = unwrap(
			await this.useCases.registerAccount.execute({
				userId: currentUser(context).id.value,
				displayName: req.displayName,
			}),
		);
		return create(RegisterAccountResponseSchema, { profile });
	}

	async getMe(_req: unknown, context: HandlerContext) {
		const profile = unwrap(
			await this.useCases.getMe.execute({
				userId: currentUser(context).id.value,
			}),
		);
		return create(GetMeResponseSchema, { profile });
	}

	async updateProfile(req: { displayName: string }, context: HandlerContext) {
		const profile = unwrap(
			await this.useCases.updateProfile.execute({
				userId: currentUser(context).id.value,
				displayName: req.displayName,
			}),
		);
		return create(UpdateProfileResponseSchema, { profile });
	}
}
