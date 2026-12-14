/**
 * Ids tipados com UUIDv7 (ADR 0051).
 *
 * Cada agregado tem o seu tipo de id. O compilador não deixa passar um
 * `CampaignId` onde se espera um `DonationId`, mesmo que os dois sejam UUIDs.
 *
 * ```ts
 * export const CampaignId = defineId("CampaignId");
 * export type CampaignId = IdOf<typeof CampaignId>;
 *
 * const id = CampaignId.new();          // novo, gerado aqui
 * const same = CampaignId.from(input);  // de um texto (proto, banco)
 * id.value;                             // "0193b0c6-…"
 * ```
 */

import { randomUUIDv7 } from "node:crypto";

const UUID_V7 =
	/^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

/** O valor de um id de um agregado. `brand` só existe para o compilador distinguir os tipos. */
export interface TypedId<Brand extends string> {
	readonly brand: Brand;
	readonly value: string;
	equals(other: TypedId<Brand>): boolean;
	toString(): string;
	toJSON(): string;
}

export interface IdFactory<Brand extends string> {
	/** Gera um id novo (UUIDv7, ordenado pelo tempo). */
	"new"(): TypedId<Brand>;
	/**
	 * Converte um texto em id. Lança `InvalidIdError` se não for um UUIDv7:
	 * o protovalidate já confere a entrada, então um id inválido aqui é um
	 * erro de programação, não de regra de negócio (ADR 0056).
	 */
	from(value: string): TypedId<Brand>;
	/** Confere sem lançar. Útil em adaptadores que leem dados de fora. */
	isValid(value: string): boolean;
}

/** Atalho para o tipo do id: `type CampaignId = IdOf<typeof CampaignId>`. */
export type IdOf<F> = F extends IdFactory<infer B> ? TypedId<B> : never;

export class InvalidIdError extends Error {
	constructor(brand: string) {
		// O valor não entra na mensagem: pode ter vindo de qualquer lugar.
		super(`invalid ${brand}: expected a UUIDv7`);
		this.name = "InvalidIdError";
	}
}

export function defineId<const Brand extends string>(
	brand: Brand,
): IdFactory<Brand> {
	const make = (value: string): TypedId<Brand> =>
		Object.freeze({
			brand,
			value,
			equals: (other: TypedId<Brand>) => other.value === value,
			toString: () => value,
			toJSON: () => value,
		});

	const isValid = (value: string) => UUID_V7.test(value);

	return {
		new: () => make(randomUUIDv7()),
		from(value: string) {
			const normalized = value.toLowerCase();
			if (!isValid(normalized)) throw new InvalidIdError(brand);
			return make(normalized);
		},
		isValid: (value: string) => isValid(value.toLowerCase()),
	};
}
