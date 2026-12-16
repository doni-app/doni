---

name: add-service
description: Cria o esqueleto de um serviço novo do Doni em Go ou TypeScript (pastas, projeto Nx, banco, health, teste, Dockerfile), copiando um esqueleto que já existe. Use quando pedirem um serviço novo, um contexto novo no mapa de contextos, ou quando um serviço do ADR 0015 ainda não tiver pasta em apps/.
---

# Criar o esqueleto de um serviço

Todo serviço do ADR 0015 já tem esqueleto em `apps/`, menos o logistics (Rust, M4) e o communication (Elixir, M7), que seguem os ADRs 0088 a 0094. Um serviço novo de verdade é raro: **antes, confira com o time** e registre a linguagem na tabela do ADR 0015 e o contexto no `docs/arquitetura/mapa-de-contextos.md` (skill `write-adr` se a decisão pedir).

Copie o esqueleto mais parecido e troque o nome:

- **Go:** `apps/beneficiary` (DDD tático) ou `apps/reputation` (script de transação, sem `internal/domain/`). O `apps/search` é o único com a `inbox` no lugar da `outbox` (só consome).
- **TS:** `apps/organization` (DDD tático) ou `apps/volunteer` (sem `src/domain/`).

O que é DDD tático e o que é script de transação está no ADR 0045.

## 1. Copie e troque o nome

O nome é em inglês, uma palavra, minúsculo (ADR 0053). Troque o nome antigo pelo novo em todos os arquivos, inclusive nos caminhos (`cmd/<nome>/`, `<nome>.module.ts`).

**Go**, além disso:

- `go.mod`: `module github.com/doni-app/doni/apps/<nome>`;
- `go.work` na raiz: acrescente `./apps/<nome>` (em ordem);
- `project.json`: `name`, `main` e `outputPath`;
- `internal/app/app.go`: `Name`;
- apague `migrations/` (vai ser gerada de novo).

**TS**, além disso:

- `package.json`: `name` (`@doni/<nome>`), `description` e `nx.name`;
- `tsconfig.json` na raiz: acrescente a referência `./apps/<nome>`;
- renomeie o módulo, a config (`load<Nome>Config`) e o teste;
- apague `migrations/`;
- rode `pnpm install` (atualiza o `pnpm-lock.yaml`).

Reescreva o `README.md`: o que o contexto faz, do que é dono, o que publica e escuta, e em que marco ganha o primeiro caso de uso.

## 2. Banco

Gere a primeira migração (precisa do Docker):

```
pnpm exec nx run <nome>:db:diff --name=init
```

Ela tem só a tabela do kit (`outbox`; no Go, `inbox` se o serviço só consome).

## 3. No cluster local

- `infra/postgres/Tiltfile`: acrescente o nome em `SERVICES` (cria o database, o usuário e o Secret `pg-<nome>`).
- `Tiltfile` na raiz: acrescente o nome nos perfis em que ele entra (pelo menos `tudo`).
- `apps/<nome>/deploy/values.yaml`, os valores do chart dos serviços (ADR 0097):

  ```yaml
  # O <nome> no chart dos serviços (infra/charts/service).
  name: <nome>
  routes: [] # os Services públicos do Connect, quando houver RPC
  ```

O Dockerfile copiado já tem o estágio `migrate`. Suba só ele com `mise run dev --only <nome>`.

## 4. Confira e faça commit

```
pnpm exec nx run-many -t lint typecheck test build db:lint db:validate -p <nome>
docker build -f apps/<nome>/Dockerfile --target prod -t doni/<nome> .
docker build -f apps/<nome>/Dockerfile --target migrate -t doni/<nome>-migrate .
```

O teste do esqueleto sobe o serviço com o Postgres das migrações e confere `/livez`, `/readyz` e a tabela do kit. Um commit: `feat(<nome>): add the service skeleton`. O escopo do commitlint é o nome do projeto Nx, que passa a existir com a pasta.

## Depois do esqueleto

O primeiro caso de uso segue `add-use-case-go` ou `add-use-case-ts`. Algumas peças só entram na primeira vez:

- **Primeiro RPC:** o contrato em `libs/contracts/proto/doni/<nome>/v1/` (skill `add-rpc`) e o handler no `Register` (Go) ou no `routes` (TS), que hoje estão vazios, e o Service público em `routes` no `deploy/values.yaml`, para a borda expor.
- **Primeira consulta SQL em Go:** `sqlc.yaml`, `internal/infrastructure/postgres/queries/`, o target `db:generate` (e `dependsOn: ["db:generate", "^generate"]` no `test`, `lint`, `build` e `serve`), o `sqlc` no Dockerfile e o `pre_cmd` no `.air.toml`. Copie do `apps/notification`.
- **Primeiro evento consumido (Go):** skill `add-event-consumer`.
