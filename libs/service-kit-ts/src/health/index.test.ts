import { fastify } from "fastify";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
	Health,
	HealthCheckTimeoutError,
	postgresCheck,
	registerHealthRoutes,
} from "./index.js";

describe("Health.ready", () => {
	it("ok quando não há verificações", async () => {
		expect(await new Health().ready()).toEqual({ status: "ok", checks: {} });
	});

	it("fail se uma falhar, e diz qual", async () => {
		const onCheckFailed = vi.fn();
		const health = new Health({ onCheckFailed })
			.addCheck("postgres", async () => {})
			.addCheck("kafka", async () => {
				throw new Error("broker down");
			});

		expect(await health.ready()).toEqual({
			status: "fail",
			checks: { postgres: "ok", kafka: "fail" },
		});
		expect(onCheckFailed).toHaveBeenCalledWith("kafka", expect.any(Error));
	});

	it("uma verificação que trava conta como falha depois do tempo limite", async () => {
		const onCheckFailed = vi.fn();
		const health = new Health({ timeoutMs: 20, onCheckFailed }).addCheck(
			"postgres",
			() => new Promise(() => {}),
		);

		expect((await health.ready()).checks.postgres).toBe("fail");
		expect(onCheckFailed.mock.calls[0]?.[1]).toBeInstanceOf(
			HealthCheckTimeoutError,
		);
	});

	it("postgresCheck roda select 1", async () => {
		const pool = { query: vi.fn().mockResolvedValue({ rows: [] }) };
		await postgresCheck(pool)();
		expect(pool.query).toHaveBeenCalledWith("select 1");
	});
});

describe("registerHealthRoutes (Fastify de verdade)", () => {
	const app = fastify();
	let healthy = true;
	registerHealthRoutes(
		app,
		new Health().addCheck("postgres", async () => {
			if (!healthy) throw new Error("down");
		}),
	);

	afterEach(() => {
		healthy = true;
	});

	it("/livez responde 200", async () => {
		const res = await app.inject({ method: "GET", url: "/livez" });
		expect(res.statusCode).toBe(200);
		expect(res.json()).toEqual({ status: "ok" });
	});

	it("/readyz responde 200 com as verificações", async () => {
		const res = await app.inject({ method: "GET", url: "/readyz" });
		expect(res.statusCode).toBe(200);
		expect(res.json()).toEqual({ status: "ok", checks: { postgres: "ok" } });
	});

	it("/readyz responde 503 se o banco cair", async () => {
		healthy = false;
		const res = await app.inject({ method: "GET", url: "/readyz" });
		expect(res.statusCode).toBe(503);
		expect(res.json().checks.postgres).toBe("fail");
	});
});
