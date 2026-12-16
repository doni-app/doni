import { create } from "@bufbuild/protobuf";
import { timestampNow } from "@bufbuild/protobuf/wkt";
import { createValidator } from "@bufbuild/protovalidate";
import { describe, expect, it } from "vitest";
import {
	UpdateProfileRequestSchema,
	UserRegisteredSchema,
} from "../identity/v1/index.js";
import { ListMyNotificationsRequestSchema } from "../notification/v1/index.js";
import { messageFor } from "./index.js";

const validator = createValidator();
// O `sub` do Zitadel (ADR 0095).
const userId = "345377791925026818";

describe("mensagens de validação", () => {
	it("regra de negócio usa a mensagem em PT-BR do próprio contrato", () => {
		const result = validator.validate(
			UpdateProfileRequestSchema,
			create(UpdateProfileRequestSchema, { displayName: "A" }),
		);
		expect(result.kind).toBe("invalid");
		if (result.kind !== "invalid") return;
		const [violation] = result.violations;
		expect(violation?.ruleId).toBe("profile.display_name.size");
		expect(violation && messageFor(violation)).toBe(
			"O nome precisa ter entre 2 e 80 letras.",
		);
	});

	it("conta letras, e não bytes", () => {
		const result = validator.validate(
			UpdateProfileRequestSchema,
			create(UpdateProfileRequestSchema, { displayName: "Zé" }),
		);
		expect(result.kind).toBe("valid");
	});

	it("regra padrão é traduzida pelo ruleId", () => {
		const result = validator.validate(
			UserRegisteredSchema,
			create(UserRegisteredSchema, { userId: "abc" }),
		);
		expect(result.kind).toBe("invalid");
		if (result.kind !== "invalid") return;
		const messages = result.violations.map((v) => [v.ruleId, messageFor(v)]);
		expect(messages).toEqual([
			["string.pattern", "Formato inválido."],
			["required", "Preencha este campo."],
		]);
	});

	it("aceita um evento válido", () => {
		const result = validator.validate(
			UserRegisteredSchema,
			create(UserRegisteredSchema, { userId, occurredAt: timestampNow() }),
		);
		expect(result.kind).toBe("valid");
	});

	it("traduz pelo fim do ruleId quando a regra vale para vários tipos", () => {
		expect(messageFor({ ruleId: "int64.gte", message: "value must be…" })).toBe(
			"Valor abaixo do permitido.",
		);
	});

	it("traduz o intervalo, que junta duas regras num ruleId só", () => {
		const result = validator.validate(
			ListMyNotificationsRequestSchema,
			create(ListMyNotificationsRequestSchema, { pageSize: 51 }),
		);
		expect(result.kind).toBe("invalid");
		if (result.kind !== "invalid") return;
		const [violation] = result.violations;
		expect(violation?.ruleId).toBe("int32.gte_lte");
		expect(violation && messageFor(violation)).toBe(
			"Valor fora do intervalo permitido.",
		);
	});
});
