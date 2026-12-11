---

status: aceita
date: 2026-12-10
---

# Usar Biome para lint e formatação do TypeScript

## Contexto e problema

O código em TypeScript, JavaScript, JSON e CSS precisa de um padrão de formatação e de regras de lint iguais para todos.

## Opções consideradas

- Biome
- ESLint + Prettier
- Oxlint + Prettier

## Decisão

Escolhida: **Biome**, porque é uma ferramenta só, rápida, para lint e formatação.

### Consequências

- Bom: um arquivo de configuração (`biome.json`) e um comando (`biome check`).
- Go, Rust e Elixir usam os formatadores da própria linguagem.

## Mais informações

Detalhes definidos na montagem da base (11/12/2026):

- **Indentação com tabs**, o padrão do Biome e o mesmo do `gofmt`. Cada pessoa escolhe a largura do tab no editor, o que ajuda quem usa fonte grande. YAML continua com espaços, porque o formato exige.
- O `.editorconfig` leva a mesma regra para qualquer editor.
- O Biome roda nos arquivos do commit pelo Lefthook ([0038](0038-conventional-commits-commitlint-e-lefthook.md)).
