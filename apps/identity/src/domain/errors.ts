import { NotFoundError, RuleError } from "@doni/service-kit-ts/result";

/** Quem está logado ainda não chamou o `RegisterAccount`. */
export class AccountNotFoundError extends NotFoundError {
	readonly code = "ACCOUNT_NOT_FOUND";
}

/**
 * O nome não tem de 2 a 80 letras depois de tirar os espaços das pontas.
 * O contrato já confere o tamanho; aqui sobra o caso de um nome feito só
 * de espaços.
 */
export class InvalidDisplayNameError extends RuleError {
	readonly code = "DISPLAY_NAME_INVALID";
}
