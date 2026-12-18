import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const kitRoot = fileURLToPath(new URL("../..", import.meta.url));

// Num processo novo e com o código compilado (dist/), como em produção:
// o sinal vai para o processo, e o OpenTelemetry carrega pelo --import.
async function startFixture() {
	const dir = await mkdtemp(join(tmpdir(), "doni-shutdown-"));
	const instrumentation = join(dir, "instrumentation.mjs");
	await writeFile(
		instrumentation,
		`import { startTelemetry } from ${JSON.stringify(join(kitRoot, "dist/otel/index.js"))};
startTelemetry({ service: "shutdown-test" });
`,
	);
	const child = spawn(
		process.execPath,
		["--import", instrumentation, "src/nest/fixtures/service.mjs"],
		{
			cwd: kitRoot,
			env: {
				...process.env,
				OTEL_TRACES_EXPORTER: "console",
				OTEL_METRICS_EXPORTER: "none",
				OTEL_LOGS_EXPORTER: "none",
				// Só o desligamento envia os spans dentro do tempo do teste.
				OTEL_BSP_SCHEDULE_DELAY: "60000",
			},
		},
	);
	const lines: string[] = [];
	let stderr = "";
	child.stderr.on("data", (data) => {
		stderr += data;
	});
	const output = createInterface({ input: child.stdout });
	output.on("line", (line) => lines.push(line));
	// "close" vem depois da última linha da saída; "exit" pode vir antes.
	const exited = once(child, "close");

	async function waitFor(prefix: string): Promise<string> {
		for (;;) {
			const seen = lines.find((line) => line.startsWith(prefix));
			if (seen) return seen;
			if (child.exitCode !== null || child.signalCode !== null) {
				throw new Error(`o serviço parou antes de "${prefix}": ${stderr}`);
			}
			await Promise.race([once(output, "line"), exited]);
		}
	}
	return { child, exited, lines, waitFor };
}

describe("desligamento do startService", () => {
	it("SIGTERM: termina o pedido em andamento, fecha o banco e envia os spans", async () => {
		const { child, exited, lines, waitFor } = await startFixture();
		try {
			const [, port, token] = (await waitFor("@ready")).split(" ");
			const request = fetch(
				`http://127.0.0.1:${port}/doni.identity.v1.IdentityService/GetMe`,
				{
					method: "POST",
					headers: {
						authorization: `Bearer ${token}`,
						"content-type": "application/json",
					},
					body: "{}",
				},
			);
			await waitFor("@started");
			child.kill("SIGTERM");

			const response = await request;
			expect(response.status).toBe(200);
			expect(await response.json()).toMatchObject({
				profile: { displayName: "ok" },
			});
			expect(await exited).toEqual([0, null]);
			expect(lines.join("\n")).toContain("IdentityService/GetMe");
		} finally {
			child.kill("SIGKILL");
		}
	}, 20_000);
});
