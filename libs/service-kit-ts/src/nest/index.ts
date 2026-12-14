/**
 * Liga o kit no Nest sobre Fastify. É a única pasta do kit que importa o
 * Nest; `domain/` e `application/` dos serviços nunca importam daqui.
 *
 * O `main.ts` de um serviço fica assim:
 *
 * ```ts
 * const config = loadConfig(baseConfig.extend({ DATABASE_URL: z.url(), … }));
 *
 * await startService({
 *   service: "identity",
 *   config,
 *   auth: { issuer: config.AUTH_ISSUER, audience: config.AUTH_AUDIENCE },
 *   module: { providers: [...] },            // injeção por token (ADR 0057)
 *   routes: (router, app) => router.service(IdentityService, app.get(IdentityHandler)),
 *   health: (health, app) => health.addCheck("postgres", postgresCheck(app.get(POOL))),
 * });
 * ```
 *
 * Sem decorators: o módulo é um objeto (o Nest 12 aceita `ModuleMetadata`
 * direto), e os serviços injetam por `useFactory` + `inject`.
 */

import type { ConnectRouter } from "@connectrpc/connect";
import { fastifyConnectPlugin } from "@connectrpc/connect-fastify";
import { createValidateInterceptor } from "@connectrpc/validate";
import type {
	DynamicModule,
	INestApplicationContext,
	ModuleMetadata,
} from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import {
	FastifyAdapter,
	type NestFastifyApplication,
} from "@nestjs/platform-fastify";
import { LoggerModule, Logger as NestPinoLogger } from "nestjs-pino";
import type { LevelWithSilent } from "pino";
import { type AuthOptions, authInterceptor } from "../auth/index.js";
import { errorInterceptor } from "../connect/index.js";
import { Health, registerHealthRoutes } from "../health/index.js";
import {
	createLogger,
	type Logger,
	type LoggerOptions,
} from "../logging/index.js";

/** Token do logger pino: `inject: [LOGGER]`. */
export const LOGGER = Symbol("doni.logger");
/** Token do `Health`: para registrar verificações num provider. */
export const HEALTH = Symbol("doni.health");

export interface StartServiceOptions {
	/** Nome do serviço: vai nos logs e nos traces. */
	service: string;
	config: { PORT: number; LOG_LEVEL: LevelWithSilent };
	auth: AuthOptions;
	/** Providers, imports e exports do serviço. */
	module: ModuleMetadata;
	routes(router: ConnectRouter, app: INestApplicationContext): void;
	health?(health: Health, app: INestApplicationContext): void;
	/** Padrão: 0.0.0.0. */
	host?: string;
	/** Só para testes. */
	logDestination?: LoggerOptions["destination"];
}

function kitModule(logger: Logger, health: Health): DynamicModule {
	class DoniKitModule {}
	return {
		module: DoniKitModule,
		global: true,
		imports: [
			// Sem log automático de cada pedido: o trace já mostra cada RPC,
			// e o log de pedido levaria os headers (inclusive o token).
			LoggerModule.forRoot({ pinoHttp: { logger, autoLogging: false } }),
		],
		providers: [
			{ provide: LOGGER, useValue: logger },
			{ provide: HEALTH, useValue: health },
		],
		exports: [LOGGER, HEALTH],
	};
}

/** Monta o serviço sem abrir a porta. Útil em testes (`app.inject`). */
export async function createService(
	options: StartServiceOptions,
): Promise<NestFastifyApplication> {
	const logger = createLogger({
		service: options.service,
		level: options.config.LOG_LEVEL,
		destination: options.logDestination,
	});
	const health = new Health({
		onCheckFailed: (name, err) =>
			logger.warn({ check: name, err }, "health check failed"),
	});

	const app = await NestFactory.create<NestFastifyApplication>(
		{
			...options.module,
			imports: [kitModule(logger, health), ...(options.module.imports ?? [])],
		},
		new FastifyAdapter(),
		{ bufferLogs: true },
	);
	app.useLogger(app.get(NestPinoLogger));
	app.enableShutdownHooks();

	options.health?.(health, app);
	const fastify = app.getHttpAdapter().getInstance();
	registerHealthRoutes(fastify, health);
	await fastify.register(fastifyConnectPlugin, {
		// A ordem importa: o primeiro é o mais de fora.
		// erro → autenticação → validação do contrato (ADR 0008) → handler
		interceptors: [
			errorInterceptor(logger),
			authInterceptor(options.auth),
			createValidateInterceptor(),
		],
		routes: (router) => options.routes(router, app),
	});

	await app.init();
	return app;
}

/** Monta o serviço e abre a porta (8080 por padrão, ADR 0080). */
export async function startService(
	options: StartServiceOptions,
): Promise<NestFastifyApplication> {
	const app = await createService(options);
	await app.listen({
		port: options.config.PORT,
		host: options.host ?? "0.0.0.0",
	});
	return app;
}
