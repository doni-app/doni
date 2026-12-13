---

status: aceita
date: 2026-12-13
---

# Lint e testes no Rust: rustfmt, clippy, fakes à mão e Testcontainers

## Contexto e problema

O Rust precisa de formatação única, de um lint alinhado com "erro como valor" ([0056](0056-erros-como-valor.md)) e de um jeito de substituir as portas nos testes.

## Opções consideradas

- clippy padrão, mais a proibição de `unwrap`, `expect` e `panic!` fora dos testes; fakes à mão
- clippy com o grupo `pedantic`; mocks com `mockall`

## Decisão

Escolhida: **`rustfmt` e `clippy`** (o padrão, mais `unwrap_used`, `expect_used` e `panic` proibidos fora dos testes, em `[workspace.lints]`). Testes com `#[test]` e `#[tokio::test]`, **fakes escritos à mão** (como no Go, [0098](0098-testes-go-com-testify.md)) e Testcontainers na integração ([0036](0036-playwright-maestro-e-testcontainers.md)).

### Consequências

- Bom: o lint cobra o modelo de erros, e não estilo.
- Bom: o mesmo jeito de testar no Go e no Rust.
- Aceito: o `pedantic` gera muito ruído para pouco ganho.
