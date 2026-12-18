import { Code, ConnectError, createRouterTransport } from "@connectrpc/connect";
import { IdentityService } from "@doni/contracts/identity/v1";
import { describe, expect, it } from "vitest";
import { seedAccount } from "./identity.ts";

const account = { email: "doador@doni.local", displayName: "Doador Exemplo" };

/** Um identity em memória, com as contas por token. */
function fakeIdentity(profiles = new Map<string, string>()) {
	const transport = createRouterTransport(({ service }) => {
		service(IdentityService, {
			getMe(_request, context) {
				const displayName = profiles.get(
					context.requestHeader.get("authorization") ?? "",
				);
				if (!displayName) throw new ConnectError("sem conta", Code.NotFound);
				return { profile: { userId: "1", displayName } };
			},
			registerAccount(request, context) {
				profiles.set(
					context.requestHeader.get("authorization") ?? "",
					request.displayName,
				);
				return { profile: { userId: "1", displayName: request.displayName } };
			},
		});
	});
	return { transport, profiles };
}

describe("seedAccount", () => {
	it("cria a conta uma vez só", async () => {
		const { transport, profiles } = fakeIdentity();

		expect(await seedAccount(transport, "t", account)).toBe("created");
		expect(await seedAccount(transport, "t", account)).toBe("existing");
		expect([...profiles]).toEqual([["Bearer t", "Doador Exemplo"]]);
	});

	it("não troca o nome que a pessoa já mudou", async () => {
		const { transport, profiles } = fakeIdentity(
			new Map([["Bearer t", "Outro nome"]]),
		);

		await seedAccount(transport, "t", account);

		expect(profiles.get("Bearer t")).toBe("Outro nome");
	});

	it("para se o identity falhar por outro motivo", async () => {
		const transport = createRouterTransport(({ service }) => {
			service(IdentityService, {
				getMe() {
					throw new ConnectError("fora do ar", Code.Unavailable);
				},
			});
		});

		await expect(seedAccount(transport, "t", account)).rejects.toThrow(
			"fora do ar",
		);
	});
});
