---

name: add-use-case-go
description: Cria um caso de uso (comando ou consulta) num serviço Go do Doni (beneficiary, inventory, donation, payment, notification, reputation), do domínio ao app.Run, com testes. Use quando pedirem uma funcionalidade nova, uma regra de negócio nova ou uma tela nova que precise de dados de um serviço Go.
---

# Criar um caso de uso em Go

O modelo é o `apps/notification`. Antes de começar, leia o caso de uso mais parecido e a seção "O modelo: notification" de `docs/linguagens/go.md`:

- comando: `internal/application/command/create_welcome.go`
- consulta paginada: `internal/application/query/list_my_notifications.go`

Se o caso de uso precisa de um RPC novo, faça primeiro a skill `add-rpc`. Se muda o banco, use a `add-migration`. Se é disparado por um evento, siga depois a `add-event-consumer`.

## 1. Comando ou consulta? (ADR 0047)

- **Comando** (verbo + coisa: `AcceptDonation`) muda o estado. Passa pelo agregado e grava pelo repositório. Devolve só o mínimo.
- **Consulta** (`Get…`, `List…`, `Search…`) só lê, por uma porta de leitura (`…Reader`) que devolve uma view (`…View`), e não o agregado. Lista é paginada por cursor (ADR 0096, pacote `page` do kit).

## 2. Domínio (`internal/domain/<agregado>/`), só no comando

- Um pacote por agregado: `donation.New`, `donation.ID`, `donation.ErrNotPending`.
- Campos privados. O agregado nasce por uma factory (`New…`) e volta do banco por `Rehydrate(Snapshot)`, sem regras (ADR 0054). `Snapshot()` devolve os campos para o repositório.
- A regra fica no método do agregado (`MarkSent`, `Accept`), e não no caso de uso.
- Erro esperado é valor (ADR 0056): `var ErrX = domainerr.Rule("X_CODE")`, `domainerr.NotFound` ou `domainerr.PermissionDenied`, com código em `MAIUSCULAS_COM_SUBLINHADO`. O `rpcerr` do kit traduz para o código do ConnectRPC. Sem `panic`.
- O id é `id.ID[tag]` com uma etiqueta privada (ADR 0051); id de usuário é `id.UserID` (ADR 0095).
- Em `domain/` só entram a biblioteca padrão, `domainerr` e `id` do kit. O `depguard` barra o resto.

## 3. Caso de uso (`internal/application/`)

1. Crie `command/<verbo_coisa>.go` ou `query/<get_coisa>.go`, com o `_test.go` ao lado.
2. Escreva `<Nome>Input` e `<Nome>Output` com os tipos do domínio (`id.UserID`, `donation.ID`). Quem traduz texto em id é a entrada (RPC ou evento).
3. Implemente uma struct com as portas como campos e o método `Execute(ctx, Input) (Output, error)`: ela satisfaz `usecase.UseCase[Input, Output]` (ADR 0057).
4. Porta nova vai em `application/port/`, como interface com o nome do papel (`DonationRepository`, `Clock`), sem prefixo `I`.
5. O teste usa as portas em memória de `application/fake/` (acrescente lá o que faltar), com testify (`require`, `assert`). Cubra o caminho feliz, cada erro e o caso "não muda nada".
6. Em `application/` não entram pgx, connect-go, franz-go nem os contratos gerados. O `depguard` confere.

## 4. Infraestrutura (`internal/infrastructure/postgres/`)

- Consulta nova em `queries/<tabela>.sql`, com o comentário `-- name: X :one|:many|:exec|:execrows` do sqlc. Rode `pnpm exec nx run <serviço>:db:generate`.
- Se é a primeira consulta do serviço (um esqueleto ainda sem `sqlc.yaml`), traga do `apps/notification` o `sqlc.yaml`, o target `db:generate` e o `sqlc` do Dockerfile e do `.air.toml` (skill `add-service`, "Depois do esqueleto").
- O adaptador implementa a porta: `<coisa>_repository.go` ou `<coisa>_reader.go`. Pega a conexão com `pgkit.Conn(ctx, pool)` (transação do `ctx`, se houver).
- Se o `Save` grava mais de uma linha (agregado + outbox), use o `Transactor.Do`. Evento de integração nunca leva dado pessoal (ADR 0049).
- Regra de unicidade: prefira `ON CONFLICT DO NOTHING` e devolva o erro do domínio quando nenhuma linha entrou. Um erro de chave única aborta a transação de quem chamou (a inbox, por exemplo).
- Teste em `postgres_test.go`, com `kittest.Postgres(t, kittest.Migrations(t, "../../../migrations")...)`.

## 5. Ligação e entrada

- Em `internal/app/app.go`, crie o caso de uso com `usecase.Instrumented(…, usecase.WithLogger(logger))` e passe para a entrada.
- RPC (`internal/entrypoint/rpc/`): o usuário vem de `auth.CurrentUser(ctx)`; erro do caso de uso volta sem tradução; enum do domínio → enum do proto num `map`. Teste com `srv.Client()` e `kittest.NewIssuer` (sem rede).
- Evento: skill `add-event-consumer`.

## 6. Confira e faça commit

```
pnpm exec nx run-many -t lint test build -p <serviço>
```

Faça um commit por camada, ou um só se for pequeno, com o escopo do serviço: `feat(<serviço>): add <UseCase>`.
