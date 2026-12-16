// Monta o organization: o único lugar que conhece o Nest (ADR 0057).
//
// Por enquanto é um esqueleto: só o health. Os casos de uso entram a partir
// do M1, ligados aqui por token com `useFactory` (skills add-use-case-ts e
// add-rpc; modelo: apps/identity/src/identity.module.ts).

import { postgresCheck } from "@doni/service-kit-ts/health";
import type { StartServiceOptions } from "@doni/service-kit-ts/nest";
import type { Pool } from "pg";
import type { OrganizationConfig } from "./config.js";
import { connect } from "./infrastructure/postgres/database.js";

export const POOL = Symbol("organization.pool");
export const DATABASE = Symbol("organization.database");

/** O que os testes podem trocar. */
export interface OrganizationServiceOverrides {
	auth?: Partial<StartServiceOptions["auth"]>;
	logDestination?: StartServiceOptions["logDestination"];
}

export function organizationService(
	config: OrganizationConfig,
	overrides: OrganizationServiceOverrides = {},
): StartServiceOptions {
	const { pool, db } = connect(config.DATABASE_URL);

	return {
		service: "organization",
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
					provide: Symbol("organization.pool-closer"),
					useFactory: (p: Pool) => ({
						onApplicationShutdown: () => p.end(),
					}),
					inject: [POOL],
				},
			],
		},
		// Ainda sem RPC: o primeiro entra aqui, com a skill add-rpc.
		routes: () => {},
		health: (health, app) =>
			health.addCheck("postgres", postgresCheck(app.get<Pool>(POOL))),
	};
}
