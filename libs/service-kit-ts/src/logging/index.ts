/**
 * Logs em JSON numa linha, no stdout, com os campos do ADR 0081:
 *
 * ```json
 * {"level":"info","time":"2026-12-11T14:02:11.000Z","service":"identity",
 *  "trace_id":"4bf9…","span_id":"00f0…","msg":"profile updated","user_id":"0193…"}
 * ```
 *
 * `trace_id` e `span_id` entram sozinhos pela instrumentação do pino no
 * OpenTelemetry (veja `otel/`).
 *
 * **Nunca logue dado pessoal**: só ids. Como rede de segurança, os campos
 * de `PERSONAL_DATA_FIELDS` saem como `[redacted]`, mesmo um nível abaixo
 * (`{ profile: { email } }`).
 */

import {
	type DestinationStream,
	type LevelWithSilent,
	type Logger,
	pino,
} from "pino";

export type { Logger };

/** Nomes de campo que nunca podem aparecer no log com o valor. */
export const PERSONAL_DATA_FIELDS = [
	"name",
	"full_name",
	"display_name",
	"email",
	"phone",
	"cpf",
	"address",
	"birth_date",
	"password",
	"token",
	"authorization",
] as const;

export interface LoggerOptions {
	service: string;
	level?: LevelWithSilent;
	/** Só para testes. Padrão: stdout. */
	destination?: DestinationStream;
}

export function createLogger(options: LoggerOptions): Logger {
	return pino(
		{
			level: options.level ?? "info",
			base: { service: options.service },
			timestamp: pino.stdTimeFunctions.isoTime,
			formatters: {
				level: (label) => ({ level: label }),
			},
			redact: {
				paths: PERSONAL_DATA_FIELDS.flatMap((field) => [field, `*.${field}`]),
				censor: "[redacted]",
			},
		},
		options.destination,
	);
}
