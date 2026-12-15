import type { UserId } from "@doni/service-kit-ts/ids";

// Eventos de domínio (ADR 0049): internos do identity, podem mudar à
// vontade. O repositório traduz para os eventos de integração do .proto.

export interface AccountRegistered {
	readonly type: "AccountRegistered";
	readonly userId: UserId;
	readonly occurredAt: Date;
}

export interface DisplayNameChanged {
	readonly type: "DisplayNameChanged";
	readonly userId: UserId;
	readonly occurredAt: Date;
}

export type AccountEvent = AccountRegistered | DisplayNameChanged;
