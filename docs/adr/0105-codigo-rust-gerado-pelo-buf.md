---

status: aceita
date: 2026-12-13
---

# Código Rust gerado pelo `buf generate`, com plugins locais

## Contexto e problema

O [0072](0072-plugins-do-buf-locais.md) deixou para o M4 a escolha entre plugins do buf e um `build.rs` no Rust.

## Opções consideradas

- `buf generate` com plugins locais, como no TS e no Go
- `build.rs`, gerando durante o `cargo build`

## Decisão

Escolhida: **`buf generate`**, com `protoc-gen-buffa` e `protoc-gen-connect-rust` ([0104](0104-connect-rust-no-logistics.md)) fixados no mise (`cargo:`). O código vai para `libs/contracts/gen/rust`, fora do git ([0071](0071-codigo-gerado-dos-contratos-fora-do-git.md)).

### Consequências

- Bom: o mesmo fluxo nas linguagens: um `generate` do Nx gera tudo.
- Ruim: os plugins são compilados na primeira instalação, o que leva alguns minutos.

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
