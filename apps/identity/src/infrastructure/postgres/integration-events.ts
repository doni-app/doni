import { create } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import {
	ProfileUpdatedSchema,
	UserRegisteredSchema,
} from "@doni/contracts/identity/v1";
import { createOutbox, type OutboxRow } from "@doni/service-kit-ts/outbox";
import type { AccountEvent } from "../../domain/events.js";

const events = createOutbox({ source: "identity", topic: "doni.identity.v1" });

/**
 * Tradutor dos eventos de domínio para os de integração (ADR 0049). Só ids,
 * nunca o nome (ADR 0049): quem precisar dele pede ao identity.
 */
export function toOutboxRows(domainEvents: AccountEvent[]): OutboxRow[] {
	return domainEvents.map(toOutboxRow);
}

function toOutboxRow(event: AccountEvent): OutboxRow {
	const userId = event.userId.value;
	const occurredAt = timestampFromDate(event.occurredAt);
	const key = { aggregateId: userId, occurredAt: event.occurredAt };
	switch (event.type) {
		case "AccountRegistered":
			return events.row({
				schema: UserRegisteredSchema,
				message: create(UserRegisteredSchema, { userId, occurredAt }),
				...key,
			});
		case "DisplayNameChanged":
			return events.row({
				schema: ProfileUpdatedSchema,
				message: create(ProfileUpdatedSchema, { userId, occurredAt }),
				...key,
			});
	}
}
