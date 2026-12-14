---

status: aceita
date: 2026-12-11
---

# Fixar as versões das ferramentas com mise

## Contexto e problema

Os três devs (e quem vier contribuir) precisam usar as mesmas versões do Node e do pnpm e, mais tarde, de Go, Rust, Elixir, `buf` e `atlas`.

## Opções consideradas

- `mise.toml`
- `devEngines` do pnpm (o pnpm baixa o Node sozinho)
- `.nvmrc` + corepack

## Decisão

Escolhida: **`mise.toml`**, porque um arquivo só fixa todas as ferramentas das quatro linguagens ([0015](0015-quatro-linguagens-por-etapas.md)).

### Consequências

- Bom: ao entrar na pasta do projeto, o mise troca as versões sozinho.
- Ruim: cada dev precisa instalar o mise e ativá-lo no shell (`mise activate`).
- Atenção: a versão do pnpm aparece em dois lugares, no `mise.toml` e no `packageManager` do `package.json` (usado pelo CI e pelo Renovate).
- O `devEngines` resolve só o Node. O corepack não vem mais com o Node desde a versão 25.
- Exceção: Erlang e Elixir ficam num `mise.toml` local, só nas pastas do Elixir ([0092](0092-erlang-e-elixir-num-mise-local.md)).
