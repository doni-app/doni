---

status: aceita
date: 2026-12-13
---

# Erros no Rust: `thiserror` no domínio e na aplicação, `anyhow` só no `main`

## Contexto e problema

Erros esperados são valores ([0056](0056-erros-como-valor.md)), e `panic` é o último recurso.

## Opções consideradas

- `thiserror` nos crates de domínio e de aplicação, `anyhow` só no `main`
- `anyhow` em tudo

## Decisão

Escolhida: **`thiserror` com erros tipados por caso de uso** (`CollectionError::WindowClosed`) e **`anyhow` só no `main`**. O clippy proíbe `unwrap`, `expect` e `panic!` fora dos testes ([0113](0113-lint-e-testes-no-rust.md)).

### Consequências

- Bom: a assinatura mostra quais erros podem acontecer, e o compilador obriga a tratá-los.
- Ruim: mais tipos de erro para escrever.

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
- Versões na decisão: `thiserror` 2.0.21, `anyhow` 1.0.105.
