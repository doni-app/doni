/**
 * Liga o OpenTelemetry antes de qualquer outro código (ADR 0031).
 *
 * Cada serviço tem um `src/instrumentation.ts`:
 *
 * ```ts
 * import { startTelemetry } from "@doni/service-kit-ts/otel";
 * startTelemetry({ service: "identity" });
 * ```
 *
 * e roda com `node --import ./dist/instrumentation.js dist/main.js`. No ESM,
 * as bibliotecas só são instrumentadas se o hook de carregamento estiver
 * registrado antes de serem importadas, por isso o `--import`.
 *
 * Para onde vai e como: pelos `OTEL_*` oficiais (ADR 0080), por exemplo
 * `OTEL_EXPORTER_OTLP_ENDPOINT=http://lgtm:4318`. Sem eles, o padrão do SDK
 * é OTLP em `localhost:4318`.
 */

import { FastifyOtelInstrumentation } from "@fastify/otel";
import { HttpInstrumentation } from "@opentelemetry/instrumentation-http";
import { PgInstrumentation } from "@opentelemetry/instrumentation-pg";
import { PinoInstrumentation } from "@opentelemetry/instrumentation-pino";
import { UndiciInstrumentation } from "@opentelemetry/instrumentation-undici";
import { startNodeSdk } from "@opentelemetry/sdk-node";
import { register } from "import-in-the-middle/register-hooks.mjs";
import { setTelemetryStop } from "./stop.js";

/** Caminhos que não geram span: o Kubernetes chama a cada poucos segundos. */
export const UNTRACED_PATHS = ["/livez", "/readyz"];

export interface TelemetryOptions {
	service: string;
}

export interface Telemetry {
	shutdown(): Promise<void>;
}

export function startTelemetry(options: TelemetryOptions): Telemetry {
	// Hook síncrono do Node 26 (module.registerHooks). O antigo
	// module.register(".../hook.mjs") está descontinuado (DEP0205).
	register();

	const sdk = startNodeSdk({
		resourceAttributes: { "service.name": options.service },
		logLevel: process.env.OTEL_LOG_LEVEL ?? "warn",
		instrumentations: [
			new HttpInstrumentation({
				ignoreIncomingRequestHook: (req) =>
					UNTRACED_PATHS.includes(req.url?.split("?")[0] ?? ""),
			}),
			new UndiciInstrumentation(),
			new PgInstrumentation(),
			// Só põe trace_id e span_id no log. O log continua saindo pelo
			// stdout (ADR 0081), e o coletor o leva para o Loki.
			new PinoInstrumentation({ disableLogSending: true }),
			new FastifyOtelInstrumentation({
				registerOnInitialization: true,
				ignorePaths: ({ url }) => UNTRACED_PATHS.includes(url),
			}),
		],
	});

	// Quem trata o SIGTERM é o startService: aqui, o processo sairia antes de
	// os pedidos em andamento terminarem.
	const shutdown = () => sdk.shutdown();
	setTelemetryStop(shutdown);
	return { shutdown };
}
