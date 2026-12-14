import { context, metrics, trace } from "@opentelemetry/api";
import { AsyncLocalStorageContextManager } from "@opentelemetry/context-async-hooks";
import {
	AggregationTemporality,
	InMemoryMetricExporter,
	MeterProvider,
	PeriodicExportingMetricReader,
} from "@opentelemetry/sdk-metrics";
import {
	InMemorySpanExporter,
	SimpleSpanProcessor,
	TracerProvider,
} from "@opentelemetry/sdk-trace";
import { afterAll, beforeEach, describe, expect, it, vi } from "vitest";
import { err, ok, type Result, RuleError } from "../result/index.js";
import { instrumented, type UseCase } from "./index.js";

const spans = new InMemorySpanExporter();
const metricExporter = new InMemoryMetricExporter(
	AggregationTemporality.CUMULATIVE,
);
const reader = new PeriodicExportingMetricReader({
	exporter: metricExporter,
	exportIntervalMillis: 60_000,
});
const meterProvider = new MeterProvider({ readers: [reader] });
context.setGlobalContextManager(new AsyncLocalStorageContextManager().enable());
trace.setGlobalTracerProvider(
	new TracerProvider({
		spanProcessors: [new SimpleSpanProcessor({ exporter: spans })],
	}),
);
metrics.setGlobalMeterProvider(meterProvider);

afterAll(async () => {
	await meterProvider.shutdown();
	trace.disable();
	metrics.disable();
	context.disable();
});

class CampaignNotDraftError extends RuleError {
	readonly code = "CAMPAIGN_NOT_DRAFT";
}

type Input = { status: "draft" | "published" | "boom" };
type Output = Result<{ status: "published" }, CampaignNotDraftError>;

class PublishCampaign implements UseCase<Input, Output> {
	async execute(input: Input): Promise<Output> {
		if (input.status === "boom") throw new TypeError("database is down");
		if (input.status !== "draft") return err(new CampaignNotDraftError());
		return ok({ status: "published" });
	}
}

const logger = { info: vi.fn(), error: vi.fn() };

beforeEach(() => {
	spans.reset();
	logger.info.mockReset();
	logger.error.mockReset();
});

async function durationPoints() {
	await reader.forceFlush();
	const last = metricExporter.getMetrics().at(-1);
	const metric = last?.scopeMetrics
		.flatMap((s) => s.metrics)
		.find((m) => m.descriptor.name === "doni.use_case.duration");
	return metric?.dataPoints.map((p) => p.attributes) ?? [];
}

describe("instrumented", () => {
	const useCase = instrumented(new PublishCampaign(), { logger });

	it("devolve o mesmo resultado e cria um span com o nome do caso de uso", async () => {
		const output = await useCase.execute({ status: "draft" });

		expect(output).toEqual({ ok: true, value: { status: "published" } });
		const [span] = spans.getFinishedSpans();
		expect(span?.name).toBe("use_case PublishCampaign");
		expect(span?.attributes["doni.use_case.outcome"]).toBe("ok");
		expect(span?.status.code).toBe(0); // UNSET
		expect(logger.info).not.toHaveBeenCalled();
	});

	it("erro de domínio: span sem falha, com o código, e log em info", async () => {
		const output = await useCase.execute({ status: "published" });

		expect(output.ok).toBe(false);
		const [span] = spans.getFinishedSpans();
		expect(span?.attributes["doni.use_case.outcome"]).toBe("domain_error");
		expect(span?.attributes["error.type"]).toBe("CAMPAIGN_NOT_DRAFT");
		expect(span?.status.code).toBe(0);
		expect(logger.info).toHaveBeenCalledWith(
			{ use_case: "PublishCampaign", error_code: "CAMPAIGN_NOT_DRAFT" },
			"use case returned a domain error",
		);
	});

	it("exceção: relança, marca o span como falha e loga em error", async () => {
		await expect(useCase.execute({ status: "boom" })).rejects.toThrow(
			"database is down",
		);

		const [span] = spans.getFinishedSpans();
		expect(span?.attributes["doni.use_case.outcome"]).toBe("exception");
		expect(span?.attributes["error.type"]).toBe("TypeError");
		expect(span?.status.code).toBe(2); // ERROR
		expect(span?.events[0]?.name).toBe("exception");
		expect(logger.error).toHaveBeenCalledOnce();
	});

	it("registra a duração com o caso de uso e o resultado", async () => {
		const points = await durationPoints();
		expect(points).toEqual(
			expect.arrayContaining([
				expect.objectContaining({
					"doni.use_case": "PublishCampaign",
					"doni.use_case.outcome": "ok",
				}),
				expect.objectContaining({
					"doni.use_case.outcome": "domain_error",
					"error.type": "CAMPAIGN_NOT_DRAFT",
				}),
				expect.objectContaining({ "doni.use_case.outcome": "exception" }),
			]),
		);
	});

	it("aceita outro nome", async () => {
		await instrumented(new PublishCampaign(), { name: "Publish" }).execute({
			status: "draft",
		});
		expect(spans.getFinishedSpans()[0]?.name).toBe("use_case Publish");
	});
});
