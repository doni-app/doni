---

status: aceita
date: 2026-12-10
---

# Validar com protovalidate, no próprio contrato

## Contexto e problema

As regras de validação ("o id é um UUID", "pelo menos 1 item") precisam valer igual no app, no NestJS e no Go.

## Opções consideradas

- protovalidate (regras no `.proto`)
- Zod
- Valibot

## Decisão

Escolhida: **protovalidate**, porque a mesma regra escrita no `.proto` vale no app, no NestJS e no Go. Funciona com o react-hook-form pelo Standard Schema.

### Consequências

- Bom: uma regra, um lugar.
- Ruim: Rust e Elixir validam à mão, porque o protovalidate não tem versão oficial para eles.
