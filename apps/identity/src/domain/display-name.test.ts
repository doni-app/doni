import { describe, expect, it } from "vitest";
import { DisplayName } from "./display-name.js";
import { InvalidDisplayNameError } from "./errors.js";

describe("DisplayName", () => {
	it("tira os espaços das pontas", () => {
		const name = DisplayName.create("  Ana Souza ");
		expect(name.ok && name.value.value).toBe("Ana Souza");
	});

	it("conta letras, e não bytes: 'Zé' tem 2", () => {
		expect(DisplayName.create("Zé").ok).toBe(true);
	});

	it("aceita 80 letras e recusa 81", () => {
		expect(DisplayName.create("á".repeat(80)).ok).toBe(true);
		expect(DisplayName.create("á".repeat(81)).ok).toBe(false);
	});

	it("recusa um nome feito só de espaços", () => {
		const name = DisplayName.create("   a   ");
		expect(name.ok).toBe(false);
		if (!name.ok) {
			expect(name.error).toBeInstanceOf(InvalidDisplayNameError);
			expect(name.error.code).toBe("DISPLAY_NAME_INVALID");
		}
	});
});
