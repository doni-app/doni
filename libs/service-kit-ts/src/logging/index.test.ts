import { describe, expect, it } from "vitest";
import { createLogger } from "./index.js";

function capture() {
	const lines: Record<string, unknown>[] = [];
	return {
		lines,
		destination: { write: (line: string) => void lines.push(JSON.parse(line)) },
	};
}

describe("createLogger", () => {
	it("escreve o formato comum: level em texto, time ISO, service e msg", () => {
		const { lines, destination } = capture();
		const logger = createLogger({ service: "identity", destination });

		logger.info({ user_id: "0193b0c6" }, "profile updated");

		expect(lines).toHaveLength(1);
		const [line] = lines;
		expect(line).toMatchObject({
			level: "info",
			service: "identity",
			msg: "profile updated",
			user_id: "0193b0c6",
		});
		expect(line?.time).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$/);
		expect(line).not.toHaveProperty("pid");
		expect(line).not.toHaveProperty("hostname");
	});

	it("esconde dado pessoal, também um nível abaixo", () => {
		const { lines, destination } = capture();
		const logger = createLogger({ service: "identity", destination });

		logger.info(
			{
				email: "ana@exemplo.com",
				profile: { phone: "66999990000", id: "0193" },
			},
			"oops",
		);

		const text = JSON.stringify(lines[0]);
		expect(text).not.toContain("ana@exemplo.com");
		expect(text).not.toContain("66999990000");
		expect(lines[0]).toMatchObject({
			email: "[redacted]",
			profile: { phone: "[redacted]", id: "0193" },
		});
	});

	it("respeita o nível", () => {
		const { lines, destination } = capture();
		const logger = createLogger({
			service: "identity",
			level: "warn",
			destination,
		});

		logger.info("hidden");
		logger.warn("shown");

		expect(lines.map((l) => l.msg)).toEqual(["shown"]);
	});
});
