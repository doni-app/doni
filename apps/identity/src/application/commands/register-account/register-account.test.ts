import { describe, expect, it } from "vitest";
import { FixedClock, InMemoryAccounts } from "../../testing/fakes.js";
import { RegisterAccount } from "./register-account.js";

const userId = "345377791925026818";
const t0 = new Date("2026-12-15T12:00:00Z");

function setup() {
	const accounts = new InMemoryAccounts();
	const clock = new FixedClock(t0);
	return { accounts, clock, register: new RegisterAccount(accounts, clock) };
}

describe("RegisterAccount", () => {
	it("cria a conta e publica o AccountRegistered", async () => {
		const { accounts, register } = setup();

		const result = await register.execute({ userId, displayName: " Ana " });

		expect(result).toEqual({
			ok: true,
			value: { userId, displayName: "Ana" },
		});
		expect(accounts.published).toEqual([
			{
				type: "AccountRegistered",
				userId: expect.objectContaining({ value: userId }),
				occurredAt: t0,
			},
		]);
	});

	it("é idempotente: a segunda chamada devolve a conta que já existe", async () => {
		const { accounts, register } = setup();
		await register.execute({ userId, displayName: "Ana" });

		const again = await register.execute({ userId, displayName: "Outro" });

		expect(again).toEqual({ ok: true, value: { userId, displayName: "Ana" } });
		expect(accounts.published).toHaveLength(1);
		expect(accounts.saves).toBe(1);
	});

	it("recusa um nome só de espaços", async () => {
		const { accounts, register } = setup();

		const result = await register.execute({ userId, displayName: "   " });

		expect(result.ok).toBe(false);
		if (!result.ok) expect(result.error.code).toBe("DISPLAY_NAME_INVALID");
		expect(accounts.saves).toBe(0);
	});
});
