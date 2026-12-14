---

status: aceita
date: 2026-12-13
---

# Rust no mise da raiz, com um workspace Cargo na raiz

## Contexto e problema

O logistics (Rust, M4) usa um kit Rust e os contratos gerados para Rust, que ficam fora da pasta do serviço. Era preciso decidir onde fixar a versão do Rust e como os crates compartilham versões.

## Opções consideradas

- Rust no `mise.toml` da raiz e um workspace Cargo na raiz
- Rust só no `mise.toml` da pasta do serviço, cada crate com as suas versões

## Decisão

Escolhida: **Rust (edition 2024) no `mise.toml` da raiz e um workspace Cargo na raiz**, com o logistics, o kit Rust e o crate dos contratos. É o equivalente do `go.work` ([0070](0070-contratos-numa-lib-so.md)).

- `[workspace.dependencies]`: versões num lugar só, como o catálogo do pnpm ([0069](0069-catalogo-do-pnpm.md)).
- `[workspace.lints]`: as regras do clippy num lugar só ([guia do Rust](../linguagens/rust.md#lint-e-testes)).

### Consequências

- Bom: um `Cargo.lock` e uma pasta `target/` para todo o Rust do repositório.
- Atenção: o Rust entra no `mise.toml` no M4, quando o código começar.

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
- Rust estável na decisão: 1.100.1.
