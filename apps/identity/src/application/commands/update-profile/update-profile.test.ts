import { describe, expect, it } from "vitest";
import { FixedClock, InMemoryAccounts } from "../../testing/fakes.js";
import { RegisterAccount } from "../register-account/register-account.js";
import { UpdateProfile } from "./update-profile.js";

const userId = "345377791925026818";
const t0 = new Date("2026-12-15T12:00:00Z");
const t1 = new Date("2026-12-15T13:00:00Z");

async function setup() {
	const accounts = new InMemoryAccounts();
	const clock = new FixedClock(t0);
	await new RegisterAccount(accounts, clock).execute({
		userId,
		displayName: "Ana",
	});
	accounts.published.length = 0;
	clock.current = t1;
	return { accounts, update: new UpdateProfile(accounts, clock) };
}

describe("UpdateProfile", () => {
	it("troca o nome e publica o DisplayNameChanged", async () => {
		const { accounts, update } = await setup();

		const result = await update.execute({ userId, displayName: "Ana Souza" });

		expect(result).toEqual({
			ok: true,
			value: { userId, displayName: "Ana Souza" },
		});
		expect(accounts.published).toEqual([
			{
				type: "DisplayNameChanged",
				userId: expect.objectContaining({ value: userId }),
				occurredAt: t1,
			},
		]);
	});

	it("com o mesmo nome, não grava nem publica nada", async () => {
		const { accounts, update } = await setup();
		const savesBefore = accounts.saves;

		const result = await update.execute({ userId, displayName: "Ana" });

		expect(result.ok).toBe(true);
		expect(accounts.saves).toBe(savesBefore);
		expect(accounts.published).toEqual([]);
	});

	it("sem conta: AccountNotFoundError", async () => {
		const { update } = await setup();

		const result = await update.execute({
			userId: "1",
			displayName: "Ana",
		});

		expect(result.ok).toBe(false);
		if (!result.ok) expect(result.error.code).toBe("ACCOUNT_NOT_FOUND");
	});
});
