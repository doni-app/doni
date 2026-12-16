// Mensagens de validação em PT-BR para mostrar nas telas (ADR 0074).
//
// - Regra de negócio: a mensagem em PT-BR vem do próprio .proto (CEL), e é usada como está.
// - Regra padrão do protovalidate: a mensagem vem em inglês, então é traduzida pelo ruleId.
//
// Serve tanto para o resultado do protovalidate quanto para os detalhes de um erro
// `InvalidArgument` vindo de um serviço (Rust e Elixir usam os mesmos ruleIds).

/** O que uma violação precisa ter para virar mensagem. */
export interface ViolationLike {
	ruleId: string;
	message: string;
}

/** Regras padrão com mensagem própria, pelo ruleId completo. */
const byRuleId: Readonly<Record<string, string>> = {
	required: "Preencha este campo.",
	"string.uuid": "Identificador inválido.",
	"string.email": "E-mail inválido.",
	"string.uri": "Endereço inválido.",
	"string.pattern": "Formato inválido.",
	"enum.defined_only": "Opção inválida.",
};

/**
 * Regras padrão pelo fim do ruleId, que é igual para vários tipos:
 * `string.min_len` e `bytes.min_len`, `int32.gte` e `int64.gte`.
 */
const byRuleSuffix: Readonly<Record<string, string>> = {
	min_len: "Texto curto demais.",
	max_len: "Texto longo demais.",
	len: "Tamanho inválido.",
	gt: "Valor abaixo do permitido.",
	gte: "Valor abaixo do permitido.",
	lt: "Valor acima do permitido.",
	lte: "Valor acima do permitido.",
	// Intervalo (gte e lte juntos, por exemplo): o ruleId junta os dois.
	gt_lt: "Valor fora do intervalo permitido.",
	gt_lte: "Valor fora do intervalo permitido.",
	gte_lt: "Valor fora do intervalo permitido.",
	gte_lte: "Valor fora do intervalo permitido.",
	min_items: "Escolha mais itens.",
	max_items: "Itens demais.",
	unique: "Há itens repetidos.",
	in: "Opção inválida.",
	not_in: "Opção inválida.",
};

/** Mensagem em PT-BR para uma violação. Regra padrão nova sem tradução: acrescente acima. */
export function messageFor(violation: ViolationLike): string {
	const exact = byRuleId[violation.ruleId];
	if (exact) return exact;
	const suffix = violation.ruleId.slice(violation.ruleId.lastIndexOf(".") + 1);
	return byRuleSuffix[suffix] ?? violation.message;
}
