---

status: aceita
date: 2026-12-11
---

# Banco no TS: driver `pg` e Drizzle 1.0

## Contexto e problema

Os serviços TS usam Drizzle ([0022](0022-sql-primeiro-e-migracoes-com-atlas.md)). Faltava escolher o driver do Postgres e a versão do Drizzle: a 0.45 é a estável, e a 1.0 está em RC desde abril de 2026, com mudanças na API de relações.

## Opções consideradas

- Driver: `pg` (node-postgres) ou `postgres` (postgres.js)
- Drizzle: 1.0 (RC) ou 0.45 (estável)

## Decisão

Escolhidos: **`pg`** e **Drizzle 1.0**.

### Consequências

- Bom: o `pg` tem instrumentação oficial do OpenTelemetry, e cada consulta aparece no rastro.
- Bom: começar na 1.0 evita migrar o código depois.
- Risco aceito: um RC pode ter bugs. As migrações são do Atlas, o que diminui o risco.

## Mais informações

- Versões na decisão: `pg` 8.23.1, `drizzle-orm` e `drizzle-kit` 1.0.0-rc.6.
- Rever quando a 1.0 estável sair.
