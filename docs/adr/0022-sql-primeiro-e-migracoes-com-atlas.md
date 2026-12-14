---

status: aceita
date: 2026-12-10
---

# SQL primeiro, com migrações de todos os serviços pelo Atlas

## Contexto e problema

Doze serviços em quatro linguagens acessam o Postgres. Era preciso decidir como escrever as consultas e como versionar as mudanças de esquema.

## Opções consideradas

- SQL primeiro (Drizzle, sqlc, SQLx, Ecto) + migrações com Atlas
- Migração com a ferramenta de cada linguagem (drizzle-kit, goose, sqlx migrate, Ecto)
- ORMs completos

## Decisão

Escolhida: **SQL primeiro**: Drizzle (TS), sqlc (Go), SQLx (Rust) e Ecto (Elixir). **Migrações de todos com Atlas**; no TS, o Atlas lê o esquema do Drizzle pelo `drizzle-kit export`. A tabela outbox fica num pacote compartilhado.

### Consequências

- Bom: os mesmos comandos e checagens no CI para os 12 serviços, com aviso de mudança perigosa.
- Bom: o SQL fica à vista e os tipos vêm gerados.
- Atenção: no Elixir, o Ecto só tem os schemas que leem e gravam. Ninguém roda `mix ecto.gen.migration`.
