---

name: add-migration
description: Muda o banco de um serviço do Doni (tabela, coluna, índice) e gera a migração com o Atlas. Use quando um caso de uso precisar guardar algo novo, quando pedirem uma tabela, coluna ou índice, ou quando o db:lint ou o db:validate falharem.
---

# Mudar o banco de um serviço

Todo serviço migra com o **Atlas Community** (ADR 0022), pelo mise (`mise install`). Precisa do Docker: o Atlas calcula as diferenças num Postgres descartável.

## 1. Mude o esquema, não o SQL

- **TS:** edite `src/infrastructure/postgres/schema.ts` (Drizzle).
- **Go:** edite `internal/infrastructure/postgres/schema.sql` (o desejado; o sqlc lê o mesmo arquivo). O `db:diff` junta a `inbox.sql` do kit antes de chamar o Atlas. Modelo: `apps/notification`.

Convenções (ADR 0053): tabela no plural, `snake_case`, `created_at`/`updated_at` como `timestamptz`. Ids de agregado são `uuid`; **id de usuário é `text`** (ADR 0095). A `outbox` vem do kit: não mude ela no serviço.

## 2. Gere a migração

```
pnpm exec nx run <serviço>:db:diff --name=<o_que_mudou>
```

Isso roda o `drizzle-kit export` (gera `tmp/schema.sql`, fora do git) e depois o `atlas migrate diff`, que cria `migrations/<data>_<nome>.sql` e atualiza o `atlas.sum`. Leia o SQL gerado.

## 3. Confira

```
pnpm exec nx run <serviço>:db:lint
pnpm exec nx run <serviço>:db:validate
pnpm exec nx run <serviço>:test
```

- O `db:lint` avisa de mudança destrutiva (apagar coluna ou tabela, `NOT NULL` sem valor padrão). Se for mesmo preciso, divida em passos: primeiro pare de usar a coluna, num deploy; depois apague, noutro.
- Os testes de integração aplicam todas as migrações num Postgres novo (`startPostgres` do kit).

## Regras

- **Nunca edite uma migração que já está na `develop`.** O `db:validate` acusa. Crie outra.
- Se o `atlas.sum` deu conflito num merge, refaça a sua migração por cima da `develop`: apague o seu arquivo, rode `db:diff` de novo e confira.
- Um commit com o `schema.ts`, a migração e o `atlas.sum` juntos.
