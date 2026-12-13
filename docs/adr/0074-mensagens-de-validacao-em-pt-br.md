---

status: aceita
date: 2026-12-11
---

# Mensagens de validação em PT-BR: CEL nas regras de negócio, mapa por ruleId nas padrão

## Contexto e problema

O protovalidate ([0008](0008-protovalidate-para-validacao.md)) devolve mensagens em inglês nas regras padrão ("value length must be at least 2 characters"). As telas são em PT-BR ([0005](0005-idioma-do-codigo-e-da-documentacao.md)). Rust e Elixir validam à mão.

## Opções consideradas

- Híbrido: regra de negócio em CEL com a mensagem em PT-BR; regra padrão traduzida pelo `ruleId` num mapa
- CEL com mensagem em PT-BR em todas as regras

## Decisão

Escolhida: **híbrido**.

```proto
string display_name = 1 [(buf.validate.field).cel = {
  id: "profile.display_name.size"
  message: "O nome precisa ter entre 2 e 80 letras."
  expression: "size(this) >= 2 && size(this) <= 80"
}];
```

As regras padrão (`string.uuid`, `required`, `string.min_len`…) são traduzidas pelo `ruleId` pela função `messageFor` de `@doni/contracts/validation` (`libs/contracts/src/validation/`), usada pelo app e pela web. Regras que valem para vários tipos (`string.min_len` e `bytes.min_len`, `int32.gte` e `int64.gte`) são traduzidas pelo fim do `ruleId`.

### Consequências

- Bom: os `.proto` ficam curtos nas regras simples.
- Bom: a tradução fica num lugar só, do lado de quem mostra a tela.
- Regra: Rust e Elixir, que validam à mão, usam **os mesmos `ruleId`s** e devolvem `InvalidArgument` com o mesmo detalhe que o protovalidate manda. Para o app, a origem fica indistinguível.

### Como confirmar

- Um teste valida uma mensagem com o protovalidate e confere o texto em PT-BR.
