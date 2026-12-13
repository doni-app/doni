---

status: aceita
date: 2026-12-13
---

# Banco no Go: pgx direto, com sqlc

## Contexto e problema

O sqlc gera o código das consultas ([0022](0022-sql-primeiro-e-migracoes-com-atlas.md)). Falta o driver que esse código usa.

## Opções consideradas

- `pgx/v5` direto, com `pgxpool`
- `database/sql` com o pgx por baixo

## Decisão

Escolhida: **`pgx/v5` direto**, com o sqlc em `sql_package: pgx/v5` e o `otelpgx` para pôr cada consulta no rastro.

### Consequências

- Bom: os tipos do Postgres (arrays, `jsonb`, `COPY`) funcionam sem adaptação.
- Bom: mais rápido que `database/sql`.
- Aceito: o código fica preso ao Postgres, que é o único banco do projeto ([0021](0021-postgresql-com-cloudnativepg.md)).

## Mais informações

- Versões na decisão: `pgx/v5` v5.13.0, `otelpgx` v0.14.0, sqlc v1.31.1.
- O sqlc e o golangci-lint entram pelo mise ([0042](0042-mise-para-versoes-das-ferramentas.md)), como binários. Instalado com `go tool`, o sqlc compila código C (o parser do Postgres).
