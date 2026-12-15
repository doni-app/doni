import { describe, expect, expectTypeOf, it } from "vitest";
import { defineId, type IdOf, InvalidIdError, UserId } from "./index.js";

const CampaignId = defineId("CampaignId");
type CampaignId = IdOf<typeof CampaignId>;
const DonationId = defineId("DonationId");
type DonationId = IdOf<typeof DonationId>;

describe("defineId", () => {
	it("gera UUIDv7 ordenados pelo tempo, ao milissegundo", async () => {
		const a = CampaignId.new();
		await new Promise((resolve) => setTimeout(resolve, 2));
		const b = CampaignId.new();
		expect(CampaignId.isValid(a.value)).toBe(true);
		expect(a.value[14]).toBe("7");
		// Dentro do mesmo milissegundo o Node não garante ordem (o resto é
		// aleatório); entre milissegundos diferentes, sim.
		expect(a.value < b.value).toBe(true);
	});

	it("from aceita UUIDv7 e normaliza para minúsculas", () => {
		const id = CampaignId.from("0193B0C6-7D2E-7C3A-9F10-2B5D8E4A1C00");
		expect(id.value).toBe("0193b0c6-7d2e-7c3a-9f10-2b5d8e4a1c00");
		expect(id.equals(CampaignId.from(id.value))).toBe(true);
	});

	it("from recusa o que não é UUIDv7, sem pôr o valor na mensagem", () => {
		const v4 = "3b241101-e2bb-4255-8caf-4136c566a962";
		expect(() => CampaignId.from(v4)).toThrow(InvalidIdError);
		expect(() => CampaignId.from("abc")).toThrow("invalid CampaignId");
		try {
			CampaignId.from("segredo");
		} catch (e) {
			expect((e as Error).message).not.toContain("segredo");
		}
	});

	it("vira texto em JSON e em template", () => {
		const id = DonationId.new();
		expect(JSON.stringify({ id })).toBe(`{"id":"${id.value}"}`);
		expect(`${id}`).toBe(id.value);
	});

	it("não deixa misturar ids de agregados diferentes", () => {
		expectTypeOf<CampaignId>().not.toEqualTypeOf<DonationId>();
		const take = (_id: CampaignId) => {};
		// @ts-expect-error: um DonationId não serve onde se espera um CampaignId
		take(DonationId.new());
		take(CampaignId.new());
	});
});

describe("UserId", () => {
	it("aceita o sub do Zitadel (ADR 0095)", () => {
		const id = UserId.from("293087340529958913");
		expect(id.value).toBe("293087340529958913");
		expect(UserId.isValid("293087340529958913")).toBe(true);
	});

	it("recusa UUID, texto e números longos demais", () => {
		expect(() => UserId.from("0193b0c6-7d2e-7c3a-9f10-2b5d8e4a1c00")).toThrow(
			"invalid UserId: expected a Zitadel subject",
		);
		expect(UserId.isValid("")).toBe(false);
		expect(UserId.isValid("1".repeat(65))).toBe(false);
	});
});
