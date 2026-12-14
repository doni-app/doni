/**
 * Configuração por variáveis de ambiente, conferida na partida (ADR 0080).
 *
 * ```ts
 * export const config = loadConfig(
 *   baseConfig.extend({ DATABASE_URL: z.url() }),
 * );
 * ```
 *
 * Se faltar algo ou estiver errado, o serviço não sobe e a mensagem
 * lista **todas** as variáveis com problema, sem mostrar os valores
 * (podem ser segredos).
 */

import { z } from "zod";

export { z };

/** O que todo serviço lê. Os `OTEL_*` ficam com o SDK do OpenTelemetry. */
export const baseConfig = z.object({
	PORT: z.coerce.number().int().min(1).max(65535).default(8080),
	LOG_LEVEL: z
		.enum(["trace", "debug", "info", "warn", "error", "fatal"])
		.default("info"),
});

export class ConfigError extends Error {
	constructor(readonly problems: string[]) {
		super(
			`invalid configuration:\n${problems.map((p) => `  - ${p}`).join("\n")}`,
		);
		this.name = "ConfigError";
	}
}

export function loadConfig<S extends z.ZodType>(
	schema: S,
	env: Record<string, string | undefined> = process.env,
): z.output<S> {
	const parsed = schema.safeParse(env);
	if (parsed.success) return parsed.data;

	const problems = parsed.error.issues.map((issue) => {
		const name = issue.path.join(".") || "(root)";
		const missing = issue.code === "invalid_type" && env[name] === undefined;
		return missing ? `${name}: missing` : `${name}: ${issue.message}`;
	});
	throw new ConfigError(problems);
}
