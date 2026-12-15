---

name: add-use-case-ts
description: Cria um caso de uso (comando ou consulta) num serviço TypeScript do Doni (identity, organization, campaign, volunteer), do domínio ao módulo Nest, com testes. Use quando pedirem uma funcionalidade nova, uma regra de negócio nova ou uma tela nova que precise de dados de um serviço TS.
---

# Criar um caso de uso em TypeScript

O modelo é o `apps/identity`. Antes de começar, leia o caso de uso mais parecido:

- comando: `src/application/commands/update-profile/`
- consulta: `src/application/queries/get-me/`

Se o caso de uso precisa de um RPC novo, faça primeiro a skill `add-rpc`. Se muda o banco, use a `add-migration`.

## 1. Comando ou consulta? (ADR 0047)

- **Comando** (verbo + coisa: `PublishCampaign`) muda o estado. Ele passa pelo agregado e grava pelo repositório, que também grava a outbox. Devolve só o mínimo.
- **Consulta** (`Get…`, `List…`, `Search…`) só lê, por uma porta de leitura (`…Reader`) em SQL. Nunca grava e não passa pelo agregado.

## 2. Domínio (`src/domain/`), só no comando

- A regra fica no agregado ou num objeto de valor, e não no caso de uso.
- O agregado nasce por `create`/`register` e volta do banco por `rehydrate` (ADR 0054). O construtor é privado.
- Um erro esperado é um valor (ADR 0056): crie uma classe em `domain/errors.ts` que estende `NotFoundError`, `RuleError` ou `PermissionDeniedError` do kit, com `code` em `MAIUSCULAS_COM_SUBLINHADO`. Não use `throw` para regra de negócio.
- Uma mudança registra um evento de domínio (`domain/events.ts`).
- Em `domain/` só entram `@doni/service-kit-ts/result` e `/ids`. O Biome barra o resto.

## 3. Caso de uso (`src/application/`)

1. Crie a pasta `commands/<verbo-coisa>/` ou `queries/<get-coisa>/`, com `<nome>.ts` e `<nome>.test.ts`.
2. Escreva `<Nome>Input` e `<Nome>Output` com tipos simples (`string`, não `UserId`). O caso de uso converte com `UserId.from` ou `XId.from`.
3. Implemente uma classe `implements UseCase<Input, Result<Output, Erros>>`, que recebe as portas pelo construtor (ADR 0057), sem decorators.
4. Se precisar de uma porta nova, ela vai em `application/ports/`, como interface com o nome do papel (`CampaignRepository`, `Clock`), sem prefixo `I`.
5. O teste usa as portas em memória de `application/testing/fakes.ts` (acrescente lá o que faltar). Cubra o caminho feliz, cada erro e o caso "não muda nada".

## 4. Infraestrutura (`src/infrastructure/`)

- O adaptador implementa a porta: `Postgres<Coisa>Repository` em `postgres/<coisa>.repository.ts` ou `Postgres<Coisa>Reader` em `…reader.ts`.
- O `save` grava o agregado e a outbox na mesma transação. O tradutor de eventos de domínio para os de integração fica em `postgres/integration-events.ts`, e um evento de integração nunca leva dado pessoal (ADR 0049).

## 5. Ligação e entrada

- No `<serviço>.module.ts`, registre o caso de uso com `useFactory` + `inject`, embrulhado em `instrumented(…, { logger })`.
- No handler (`entrypoints/connect/`): `unwrap(await useCase.execute(...))` e `create(<Rpc>ResponseSchema, …)`. O usuário vem de `currentUser(context).id`.
- Acrescente um caso ao teste de integração do handler (Postgres de verdade, ver o identity).

## 6. Confira e faça commit

```
pnpm exec nx run-many -t lint typecheck test -p <serviço>
```

Faça um commit por camada, ou um só se for pequeno, com o escopo do serviço: `feat(<serviço>): add <UseCase>`.
