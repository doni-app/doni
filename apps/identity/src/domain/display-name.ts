import { err, ok, type Result } from "@doni/service-kit-ts/result";
import { InvalidDisplayNameError } from "./errors.js";

const MIN_LETTERS = 2;
const MAX_LETTERS = 80;

/** O nome que aparece nas telas. Mesma regra do contrato (ADR 0074). */
export class DisplayName {
	private constructor(readonly value: string) {}

	/**
	 * Tira os espaços das pontas e confere o tamanho. Conta letras (code
	 * points), e não bytes nem unidades UTF-16, como o `size()` do CEL.
	 */
	static create(raw: string): Result<DisplayName, InvalidDisplayNameError> {
		const value = raw.trim();
		const letters = [...value].length;
		if (letters < MIN_LETTERS || letters > MAX_LETTERS) {
			return err(new InvalidDisplayNameError());
		}
		return ok(new DisplayName(value));
	}

	/** Só para o repositório: o valor do banco já foi conferido. */
	static rehydrate(value: string): DisplayName {
		return new DisplayName(value);
	}

	equals(other: DisplayName): boolean {
		return other.value === this.value;
	}
}
