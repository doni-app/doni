import { UserId } from "@doni/service-kit-ts/ids";
import { describe, expect, it } from "vitest";
import { Account } from "./account.js";
import { DisplayName } from "./display-name.js";

const userId = UserId.from("345377791925026818");
const t0 = new Date("2026-12-15T12:00:00Z");
const t1 = new Date("2026-12-15T13:00:00Z");

function name(value: string) {
	const result = DisplayName.create(value);
	if (!result.ok) throw result.error;
	return result.value;
}

describe("Account", () => {
	it("register cria a conta nova e registra o AccountRegistered", () => {
		const account = Account.register(userId, name("Ana"), t0);

		expect(account.isNew).toBe(true);
		expect(account.displayName.value).toBe("Ana");
		expect(account.createdAt).toEqual(t0);
		expect(account.pullEvents()).toEqual([
			{ type: "AccountRegistered", userId, occurredAt: t0 },
		]);
		expect(account.pullEvents()).toEqual([]);
	});

	it("rehydrate não gera eventos", () => {
		const account = Account.rehydrate({
			userId,
			displayName: name("Ana"),
			createdAt: t0,
			updatedAt: t0,
		});

		expect(account.isNew).toBe(false);
		expect(account.pullEvents()).toEqual([]);
	});

	it("rename troca o nome e registra o DisplayNameChanged", () => {
		const account = Account.rehydrate({
			userId,
			displayName: name("Ana"),
			createdAt: t0,
			updatedAt: t0,
		});

		expect(account.rename(name("Ana Souza"), t1)).toBe(true);
		expect(account.displayName.value).toBe("Ana Souza");
		expect(account.updatedAt).toEqual(t1);
		expect(account.pullEvents()).toEqual([
			{ type: "DisplayNameChanged", userId, occurredAt: t1 },
		]);
	});

	it("rename com o mesmo nome não muda nada", () => {
		const account = Account.rehydrate({
			userId,
			displayName: name("Ana"),
			createdAt: t0,
			updatedAt: t0,
		});

		expect(account.rename(name("  Ana "), t1)).toBe(false);
		expect(account.updatedAt).toEqual(t0);
		expect(account.pullEvents()).toEqual([]);
	});
});
