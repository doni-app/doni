---

status: aceita
date: 2026-12-11
---

# Logs no TS com pino

## Contexto e problema

Os logs seguem o formato comum ([0081](0081-logs-em-json-sem-dados-pessoais.md)), com `trace_id` e `span_id` em cada linha.

## Opções consideradas

- pino com `nestjs-pino`
- O logger do Nest em modo JSON

## Decisão

Escolhida: **pino com `nestjs-pino`**. A instrumentação do OTel acrescenta `trace_id` e `span_id`.

### Consequências

- Bom: o formato comum sai sem código próprio.
- Aceito: o logger do Nest não traz o `trace_id` sozinho.

## Mais informações

- Versões na decisão: `pino` 10.4.0, `nestjs-pino` 5.3.2.
