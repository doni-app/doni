import { describe, expect, it } from "vitest";
import {
	DomainError,
	err,
	NotFoundError,
	ok,
	type Result,
	RuleError,
} from "./index.js";

class CampaignNotFoundError extends NotFoundError {
	readonly code = "CAMPAIGN_NOT_FOUND";
}

class CampaignNotDraftError extends RuleError {
	readonly code = "CAMPAIGN_NOT_DRAFT";
}

function publish(
	status: "draft" | "published" | undefined,
): Result<
	{ status: "published" },
	CampaignNotFoundError | CampaignNotDraftError
> {
	if (!status) return err(new CampaignNotFoundError());
	if (status !== "draft") return err(new CampaignNotDraftError());
	return ok({ status: "published" });
}

describe("Result", () => {
	it("carrega o valor no caminho feliz", () => {
		const r = publish("draft");
		expect(r).toEqual({ ok: true, value: { status: "published" } });
	});

	it("carrega o erro, e o TypeScript estreita o tipo", () => {
		const r = publish("published");
		expect(r.ok).toBe(false);
		if (!r.ok) {
			expect(r.error).toBeInstanceOf(CampaignNotDraftError);
			expect(r.error.kind).toBe("rule");
			expect(r.error.code).toBe("CAMPAIGN_NOT_DRAFT");
		}
	});

	it("ok() sem valor serve para comandos que não devolvem nada", () => {
		expect(ok()).toEqual({ ok: true, value: undefined });
	});
});

describe("DomainError", () => {
	it("tem o nome da classe concreta e é um Error", () => {
		const e = new CampaignNotFoundError("campaign 0193 not found");
		expect(e).toBeInstanceOf(DomainError);
		expect(e).toBeInstanceOf(Error);
		expect(e.name).toBe("CampaignNotFoundError");
		expect(e.kind).toBe("not_found");
		expect(e.message).toBe("campaign 0193 not found");
	});
});
