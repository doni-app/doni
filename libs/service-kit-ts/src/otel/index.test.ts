import { execFile } from "node:child_process";
import { mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import { describe, expect, it } from "vitest";

const run = promisify(execFile);
const kitRoot = fileURLToPath(new URL("../..", import.meta.url));

// O teste roda o código compilado (dist/) num processo novo, como o
// serviço roda de verdade: node --import instrumentation.js app.mjs
describe("startTelemetry", () => {
	it("instrumenta o pino importado depois: o log ganha trace_id e span_id", async () => {
		const dir = await mkdtemp(join(tmpdir(), "doni-otel-"));
		const register = join(dir, "instrumentation.mjs");
		await writeFile(
			register,
			`import { startTelemetry } from ${JSON.stringify(join(kitRoot, "dist/otel/index.js"))};
startTelemetry({ service: "otel-test" });
`,
		);

		const { stdout, stderr } = await run(
			process.execPath,
			["--import", register, join(kitRoot, "src/otel/fixtures/app.mjs")],
			{
				cwd: kitRoot,
				env: {
					...process.env,
					// Com "none" não há TracerProvider, e o span não tem trace_id.
					OTEL_TRACES_EXPORTER: "console",
					OTEL_METRICS_EXPORTER: "none",
					OTEL_LOGS_EXPORTER: "none",
				},
			},
		);

		const line = stdout
			.split("\n")
			.filter((l) => l.startsWith('{"'))
			.map((l) => JSON.parse(l))
			.find((l) => l.msg === "inside a span");
		expect(line, stderr).toBeDefined();
		expect(line.trace_id).toMatch(/^[0-9a-f]{32}$/);
		expect(line.span_id).toMatch(/^[0-9a-f]{16}$/);
		expect(stderr).not.toContain("DeprecationWarning");
	});
});
