---

status: aceita
date: 2026-12-13
---

# No Rust, um crate por camada

## Contexto e problema

O [0052](0052-pastas-dentro-dos-servicos.md) deixou para o M4 a escolha entre crates próprios para `domain` e `application` ou um crate só com módulos.

## Opções consideradas

- Três crates: domínio, aplicação e o binário
- Um crate só, com módulos

## Decisão

Escolhida: **três crates**: `logistics-domain`, `logistics-application` e `logistics` (o binário, com `entrypoints/` e `infrastructure/`).

### Consequências

- Bom: o compilador garante a regra de dependência ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)). O domínio não consegue importar o banco, porque a dependência não existe no crate dele.
- Ruim: mais arquivos `Cargo.toml` para manter.
