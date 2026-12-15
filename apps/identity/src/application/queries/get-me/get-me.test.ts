import { describe, expect, it } from "vitest";
import { RegisterAccount } from "../../commands/register-account/register-account.js";
import { FixedClock, InMemoryAccounts } from "../../testing/fakes.js";
import { GetMe } from "./get-me.js";

const userId = "345377791925026818";

describe("GetMe", () => {
	it("devolve o perfil de quem tem conta", async () => {
		const accounts = new InMemoryAccounts();
		await new RegisterAccount(accounts, new FixedClock(new Date())).execute({
			userId,
			displayName: "Ana",
		});

		const result = await new GetMe(accounts.profiles).execute({ userId });

		expect(result).toEqual({ ok: true, value: { userId, displayName: "Ana" } });
	});

	it("sem conta: AccountNotFoundError", async () => {
		const result = await new GetMe(new InMemoryAccounts().profiles).execute({
			userId,
		});

		expect(result.ok).toBe(false);
		if (!result.ok) expect(result.error.code).toBe("ACCOUNT_NOT_FOUND");
	});
});
