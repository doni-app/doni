---

status: aceita
date: 2026-12-13
---

# Logs no Go com `log/slog`

## Contexto e problema

Os logs seguem o formato comum ([0081](0081-logs-em-json-sem-dados-pessoais.md)), com `trace_id` e `span_id`.

## Opções consideradas

- `log/slog`, da biblioteca padrão
- zap ou zerolog

## Decisão

Escolhida: **`log/slog` com saída JSON**. O `service-kit-go` traz um handler pequeno que lê o `trace_id` e o `span_id` do `context` e os põe em cada linha.

### Consequências

- Bom: sem dependência, e é o padrão do Go desde a versão 1.21.
- Aceito: zap e zerolog são mais rápidos, mas o log não é gargalo nos serviços do Doni.
