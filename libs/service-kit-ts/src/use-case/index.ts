/**
 * A interface comum dos casos de uso e o `instrumented` (ADR 0046).
 *
 * Todo caso de uso tem `execute(input) → output`. O `instrumented` embrulha
 * qualquer um com rastreio, métrica e log, num lugar só:
 *
 * ```ts
 * { provide: UpdateProfile,
 *   useFactory: (repo, clock, logger) =>
 *     instrumented(new UpdateProfile(repo, clock), { logger }),
 *   inject: [PROFILE_REPOSITORY, CLOCK, LOGGER] }
 * ```
 */

import {
	type Attributes,
	metrics,
	SpanStatusCode,
	trace,
} from "@opentelemetry/api";
import { DomainError } from "../result/index.js";

export interface UseCase<Input, Output> {
	execute(input: Input): Promise<Output>;
}

/** O mínimo de logger de que o kit precisa. O pino já serve. */
export interface UseCaseLogger {
	info(fields: object, message: string): void;
	error(fields: object, message: string): void;
}

export interface InstrumentedOptions {
	/** Nome nos spans, métricas e logs. Padrão: o nome da classe. */
	name?: string;
	logger?: UseCaseLogger;
}

const SCOPE = "@doni/service-kit-ts";

/** Resultado de uma execução, para span, métrica e log. */
type Outcome = "ok" | "domain_error" | "exception";

export function instrumented<Input, Output>(
	useCase: UseCase<Input, Output>,
	options: InstrumentedOptions = {},
): UseCase<Input, Output> {
	const name = options.name ?? useCase.constructor.name;
	const logger = options.logger;

	return {
		execute(input) {
			// Pega o tracer e o meter na hora: o SDK pode ter sido ligado depois.
			const tracer = trace.getTracer(SCOPE);
			const duration = metrics
				.getMeter(SCOPE)
				.createHistogram("doni.use_case.duration", {
					description: "Duração de cada execução de caso de uso",
					unit: "s",
				});

			return tracer.startActiveSpan(`use_case ${name}`, async (span) => {
				const start = performance.now();
				const attributes: Attributes = { "doni.use_case": name };
				let outcome: Outcome = "ok";

				try {
					const output = await useCase.execute(input);
					const error = domainErrorOf(output);
					if (error) {
						// Erro esperado: não marca o span como falha.
						outcome = "domain_error";
						attributes["error.type"] = error.code;
						logger?.info(
							{ use_case: name, error_code: error.code },
							"use case returned a domain error",
						);
					}
					return output;
				} catch (exception) {
					outcome = "exception";
					attributes["error.type"] =
						exception instanceof Error ? exception.name : "unknown";
					span.recordException(exception as Error);
					span.setStatus({ code: SpanStatusCode.ERROR });
					logger?.error({ use_case: name, err: exception }, "use case failed");
					throw exception;
				} finally {
					attributes["doni.use_case.outcome"] = outcome;
					span.setAttributes(attributes);
					span.end();
					duration.record((performance.now() - start) / 1000, attributes);
				}
			});
		},
	};
}

function domainErrorOf(output: unknown): DomainError | undefined {
	if (
		typeof output === "object" &&
		output !== null &&
		"ok" in output &&
		output.ok === false &&
		"error" in output &&
		output.error instanceof DomainError
	) {
		return output.error;
	}
	return undefined;
}
