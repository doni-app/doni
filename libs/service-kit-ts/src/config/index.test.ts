import { describe, expect, it } from "vitest";
import { baseConfig, ConfigError, loadConfig, z } from "./index.js";

const schema = baseConfig.extend({
	DATABASE_URL: z.url(),
	KAFKA_BROKERS: z.string().min(1),
});

describe("loadConfig", () => {
	it("lê, converte e aplica os padrões", () => {
		const config = loadConfig(schema, {
			DATABASE_URL: "postgres://doni@localhost:5432/identity",
			KAFKA_BROKERS: "localhost:9092",
		});
		expect(config).toEqual({
			PORT: 8080,
			LOG_LEVEL: "info",
			DATABASE_URL: "postgres://doni@localhost:5432/identity",
			KAFKA_BROKERS: "localhost:9092",
		});
	});

	it("converte PORT de texto para número", () => {
		const config = loadConfig(baseConfig, { PORT: "3000" });
		expect(config.PORT).toBe(3000);
	});

	it("lista todos os problemas de uma vez, sem mostrar valores", () => {
		const attempt = () =>
			loadConfig(schema, {
				PORT: "abc",
				DATABASE_URL: "senha-secreta-nao-e-url",
			});

		expect(attempt).toThrow(ConfigError);
		try {
			attempt();
		} catch (e) {
			const error = e as ConfigError;
			expect(error.problems).toHaveLength(3);
			expect(error.problems).toContain("KAFKA_BROKERS: missing");
			expect(error.message).toMatch(/PORT: /);
			expect(error.message).toMatch(/DATABASE_URL: /);
			expect(error.message).not.toContain("senha-secreta");
		}
	});
});
