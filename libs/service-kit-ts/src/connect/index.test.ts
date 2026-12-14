import { Code, ConnectError, type UnaryRequest } from "@connectrpc/connect";
import { describe, expect, it, vi } from "vitest";
import {
	err,
	NotFoundError,
	ok,
	PermissionDeniedError,
	RuleError,
} from "../result/index.js";
import { errorInterceptor, toConnectError, unwrap } from "./index.js";

class CampaignNotFoundError extends NotFoundError {
	readonly code = "CAMPAIGN_NOT_FOUND";
}
class CampaignNotDraftError extends RuleError {
	readonly code = "CAMPAIGN_NOT_DRAFT";
}
class NotCampaignOwnerError extends PermissionDeniedError {
	readonly code = "NOT_CAMPAIGN_OWNER";
}

describe("toConnectError", () => {
	it.each([
		[new CampaignNotFoundError("campaign 0193 not found"), Code.NotFound],
		[new CampaignNotDraftError(), Code.FailedPrecondition],
		[new NotCampaignOwnerError(), Code.PermissionDenied],
	])("%s → código certo, e só o code estável na mensagem", (error, code) => {
		const connect = toConnectError(error);
		expect(connect.code).toBe(code);
		expect(connect.rawMessage).toBe(error.code);
		expect(connect.message).not.toContain("0193");
		expect(connect.cause).toBe(error);
	});
});

describe("unwrap", () => {
	it("devolve o valor", () => {
		expect(unwrap(ok(42))).toBe(42);
	});

	it("lança o ConnectError do erro de domínio", () => {
		expect(() => unwrap(err(new CampaignNotDraftError()))).toThrow(
			expect.objectContaining({ code: Code.FailedPrecondition }),
		);
	});
});

describe("errorInterceptor", () => {
	const req = {
		url: "/doni.identity.v1.IdentityService/GetMe",
	} as UnaryRequest;
	const run = (error: unknown, logger = { error: vi.fn() }) =>
		errorInterceptor(logger)(() => Promise.reject(error))(req);

	it("exceção inesperada vira internal, sem a mensagem original, e vai para o log", async () => {
		const logger = { error: vi.fn() };
		const failure = new Error('relation "profiles" does not exist');

		const thrown = await run(failure, logger).catch((e: unknown) => e);

		expect(thrown).toBeInstanceOf(ConnectError);
		expect((thrown as ConnectError).code).toBe(Code.Internal);
		expect((thrown as ConnectError).message).not.toContain("profiles");
		expect(logger.error).toHaveBeenCalledWith(
			{ err: failure, procedure: req.url },
			"unexpected error in RPC",
		);
	});

	it("deixa passar um ConnectError", async () => {
		const original = new ConnectError("bad", Code.InvalidArgument);
		await expect(run(original)).rejects.toBe(original);
	});

	it("traduz um DomainError lançado por engano", async () => {
		const thrown = await run(new CampaignNotFoundError()).catch(
			(e: unknown) => e,
		);
		expect((thrown as ConnectError).code).toBe(Code.NotFound);
	});
});
