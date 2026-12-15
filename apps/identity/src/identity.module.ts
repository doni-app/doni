// Monta o identity: o único lugar que conhece o Nest (ADR 0057). Os casos
// de uso são classes comuns, ligadas aqui por token com `useFactory`.

import { IdentityService } from "@doni/contracts/identity/v1";
import { postgresCheck } from "@doni/service-kit-ts/health";
import { LOGGER, type StartServiceOptions } from "@doni/service-kit-ts/nest";
import {
	instrumented,
	type UseCaseLogger,
} from "@doni/service-kit-ts/use-case";
import type { Pool } from "pg";
import { RegisterAccount } from "./application/commands/register-account/register-account.js";
import { UpdateProfile } from "./application/commands/update-profile/update-profile.js";
import type { AccountRepository } from "./application/ports/account-repository.js";
import type { Clock } from "./application/ports/clock.js";
import type { ProfileReader } from "./application/ports/profile-reader.js";
import { GetMe } from "./application/queries/get-me/get-me.js";
import type { IdentityConfig } from "./config.js";
import { IdentityHandler } from "./entrypoints/connect/identity.handler.js";
import { connect, type Database } from "./infrastructure/postgres/database.js";
import { PostgresAccountRepository } from "./infrastructure/postgres/postgres-account.repository.js";
import { PostgresProfileReader } from "./infrastructure/postgres/postgres-profile.reader.js";
import { SystemClock } from "./infrastructure/system-clock.js";

export const POOL = Symbol("identity.pool");
export const DATABASE = Symbol("identity.database");
export const ACCOUNT_REPOSITORY = Symbol("identity.account-repository");
export const PROFILE_READER = Symbol("identity.profile-reader");
export const CLOCK = Symbol("identity.clock");

/** O que os testes podem trocar. */
export interface IdentityServiceOverrides {
	auth?: Partial<StartServiceOptions["auth"]>;
	logDestination?: StartServiceOptions["logDestination"];
}

export function identityService(
	config: IdentityConfig,
	overrides: IdentityServiceOverrides = {},
): StartServiceOptions {
	const { pool, db } = connect(config.DATABASE_URL);

	return {
		service: "identity",
		config,
		auth: {
			issuer: config.AUTH_ISSUER,
			audience: config.AUTH_AUDIENCE,
			...overrides.auth,
		},
		logDestination: overrides.logDestination,
		module: {
			providers: [
				{ provide: POOL, useValue: pool },
				{ provide: DATABASE, useValue: db },
				{
					// Fecha o pool quando o Nest desliga (SIGTERM do Kubernetes).
					provide: Symbol("identity.pool-closer"),
					useFactory: (p: Pool) => ({
						onApplicationShutdown: () => p.end(),
					}),
					inject: [POOL],
				},
				{
					provide: ACCOUNT_REPOSITORY,
					useFactory: (d: Database) => new PostgresAccountRepository(d),
					inject: [DATABASE],
				},
				{
					provide: PROFILE_READER,
					useFactory: (d: Database) => new PostgresProfileReader(d),
					inject: [DATABASE],
				},
				{ provide: CLOCK, useValue: new SystemClock() },
				{
					provide: IdentityHandler,
					useFactory: (
						accounts: AccountRepository,
						profiles: ProfileReader,
						clock: Clock,
						logger: UseCaseLogger,
					) =>
						new IdentityHandler({
							registerAccount: instrumented(
								new RegisterAccount(accounts, clock),
								{ logger },
							),
							updateProfile: instrumented(new UpdateProfile(accounts, clock), {
								logger,
							}),
							getMe: instrumented(new GetMe(profiles), { logger }),
						}),
					inject: [ACCOUNT_REPOSITORY, PROFILE_READER, CLOCK, LOGGER],
				},
			],
		},
		routes: (router, app) =>
			router.service(IdentityService, app.get(IdentityHandler)),
		health: (health, app) =>
			health.addCheck("postgres", postgresCheck(app.get<Pool>(POOL))),
	};
}
