---

status: aceita
date: 2026-12-10
---

# Conventional Commits com commitlint e Lefthook, e versões com nx release

## Contexto e problema

Com três devs e contribuidores de fora, o histórico precisa ser legível e o changelog precisa sair sozinho. Formatação e mensagem de commit devem ser checadas antes do push.

## Opções consideradas

- Conventional Commits + commitlint + Lefthook; changelog e versões com `nx release`
- Husky
- Sem padrão nem hooks

## Decisão

Escolhida: **Conventional Commits + commitlint + Lefthook**, com changelog e versões pelo `nx release`. O histórico fica legível e o changelog é automático. O Lefthook roda nas 4 linguagens sem depender do Node.

### Consequências

- Bom: `feat(web): add donation form` diz o tipo da mudança e onde ela aconteceu.
- Bom: os hooks são instalados sozinhos no `pnpm install` ([0003](0003-pnpm-12-e-node-26.md)).

## Mais informações

Detalhes definidos na montagem da base (11/12/2026):

- **Escopo do commit:** o nome de um projeto do Nx (`@commitlint/config-nx-scopes`) ou um dos extras `deps`, `ci`, `docs` e `release`. O escopo é opcional (`chore: configure biome`).
- **Hooks de hoje:** `pre-commit` roda o Biome nos arquivos do commit e corrige o que puder; `commit-msg` roda o commitlint. Os testes dos arquivos alterados entram quando houver projetos.
- Os hooks chamam `node_modules/.bin` direto, para não depender do pnpm no PATH (por exemplo, ao commitar pela interface do editor).
