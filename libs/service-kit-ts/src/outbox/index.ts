/**
 * A outbox (ADR 0020): eventos de integração gravados na mesma transação
 * da mudança. Ninguém publica no Kafka direto; o Debezium lê a tabela.
 *
 * No esquema Drizzle do serviço:
 *
 * ```ts
 * export { outbox } from "@doni/service-kit-ts/outbox";
 * ```
 *
 * No repositório (ADR 0055):
 *
 * ```ts
 * const events = createOutbox({ source: "identity", topic: "doni.identity.v1" });
 *
 * await db.transaction(async (tx) => {
 *   await tx.insert(profiles).values(toRow(profile));
 *   await tx.insert(outbox).values(
 *     events.row({ schema: UserRegisteredSchema, message, aggregateId, occurredAt }),
 *   );
 * });
 * ```
 */

import { randomUUIDv7 } from "node:crypto";
import {
	type DescMessage,
	type MessageShape,
	toBinary,
} from "@bufbuild/protobuf";
import { context, propagation } from "@opentelemetry/api";
import { bytea, pgTable, text, timestamp, uuid } from "drizzle-orm/pg-core";

export const outbox = pgTable("outbox", {
	id: uuid("id").primaryKey(),
	topic: text("topic").notNull(),
	aggregateId: text("aggregate_id").notNull(),
	type: text("type").notNull(),
	source: text("source").notNull(),
	occurredAt: timestamp("occurred_at", {
		withTimezone: true,
		mode: "date",
	}).notNull(),
	traceparent: text("traceparent"),
	payload: bytea("payload").notNull(),
	// Ninguém escreve: o valor padrão vira o header ce_specversion (schema.sql).
	specversion: text("specversion").notNull().default("1.0"),
});

export type OutboxRow = typeof outbox.$inferInsert;

export interface IntegrationEvent<Desc extends DescMessage> {
	/** O schema gerado do `.proto`, como `UserRegisteredSchema`. */
	schema: Desc;
	message: MessageShape<Desc>;
	/** Id do agregado (ou o `UserId`, ADR 0095): vira a chave da mensagem no Kafka. */
	aggregateId: string;
	occurredAt: Date;
}

export interface OutboxOptions {
	/** O serviço que publica: vai no header `ce_source`. */
	source: string;
	/** O tópico do contexto: `doni.<contexto>.v1` (ADR 0009). */
	topic: string;
}

export function createOutbox(options: OutboxOptions) {
	return {
		row<Desc extends DescMessage>(event: IntegrationEvent<Desc>): OutboxRow {
			return {
				id: randomUUIDv7(),
				topic: options.topic,
				aggregateId: event.aggregateId,
				type: event.schema.typeName,
				source: options.source,
				occurredAt: event.occurredAt,
				traceparent: currentTraceparent(),
				payload: Buffer.from(toBinary(event.schema, event.message)),
			};
		},
	};
}

/** O `traceparent` do span ativo, para o trace atravessar o Kafka (ADR 0031). */
function currentTraceparent(): string | null {
	const carrier: Record<string, string> = {};
	propagation.inject(context.active(), carrier);
	return carrier.traceparent ?? null;
}
