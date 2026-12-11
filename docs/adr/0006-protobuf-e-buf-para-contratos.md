---

status: aceita
date: 2026-12-10
---

# Usar Protobuf e Buf como fonte dos contratos

## Contexto e problema

Serviços em quatro linguagens e dois apps precisam concordar sobre as mesmas mensagens. Escrever os tipos à mão em cada linguagem gera divergência.

## Opções consideradas

- Protobuf + Buf
- TypeSpec
- OpenAPI

## Decisão

Escolhida: **Protobuf + Buf**, porque um só arquivo `.proto` gera os tipos para TS, Go, Rust e Elixir, e o Buf barra no CI mudanças que quebram quem usa o contrato.

### Consequências

- Bom: uma fonte única de tipos, do serviço ao app ([0007](0007-connectrpc-ate-os-apps.md)) e nos eventos ([0009](0009-formato-dos-eventos.md)).
- Bom: `buf breaking` impede, por exemplo, apagar um campo que alguém usa.
