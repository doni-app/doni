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

## Mais informações

- **Edição (2026-12-16):** no cluster, as migrações rodam num Job com o estágio `migrate` do Dockerfile de cada serviço ([0097](0097-um-chart-para-os-servicos-e-migracoes-num-job.md)). Atlas Community atualizado para a 1.4.4.

- **Edição (2026-12-15):** usamos o **Atlas Community** (Apache 2.0), instalado pelo mise. A versão oficial tem licença fechada, e o lint dela é pago depois de 30 dias de teste. A Community faz `migrate diff`, `apply`, `lint` (avisa de mudança destrutiva), `validate` e `hash`.
- A Community não lê o esquema do Drizzle direto (`external_schema`). No TS, o `drizzle-kit export` grava `tmp/schema.sql` (fora do git) e o Atlas lê esse arquivo. Os targets do Nx fazem as duas coisas: `nx run identity:db:diff --name=<o_que_mudou>`.
- Também ficam de fora da Community: o operator do Kubernetes, o `migrate down`, views, triggers e functions, e as regras de lint específicas do Postgres. No cluster, as migrações rodam num Job com a imagem `arigaio/atlas:<versão>-community` (decidido no ambiente local, passo 6.6). Se faltar lint do Postgres, o Squawk (Apache 2.0) é a opção.
- As pastas `migrations/` (com o `atlas.sum`) vão para o git. Os testes aplicam esses `.sql` direto num Postgres do Testcontainers, sem o binário do Atlas (`startPostgres` do kit TS).
