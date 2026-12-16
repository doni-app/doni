---

name: add-rpc
description: Acrescenta um RPC ou um campo num contrato Protobuf do Doni (libs/contracts) e liga no serviço. Use quando um app, a web ou outro serviço precisar de uma operação ou de um dado novo de um serviço, ou quando pedirem para mudar um .proto.
---

# Acrescentar um RPC

Os contratos ficam em `libs/contracts/proto/doni/<contexto>/v1/` (ADRs 0006, 0070). O código gerado não vai para o git (ADR 0071): o Nx gera de novo com `generate`.

## 1. Onde

- **Para app e web:** `<Contexto>Service`, em `<contexto>_service.proto`.
- **Só para outros serviços:** `<Contexto>InternalService`, que o Envoy bloqueia na borda (ADR 0073).
- **Evento** (não RPC): `events.proto`, e também no `asyncapi.yaml`. Só ids e dados de instituição; nenhum dado pessoal de pessoa física (ADR 0049).

## 2. Escreva

- O RPC tem o nome do caso de uso: `rpc PublishCampaign(PublishCampaignRequest) returns (PublishCampaignResponse)` (ADR 0053).
- Comente o RPC e os campos em PT-BR.
- **Validação no contrato** (ADR 0008):
  - regra padrão: `(buf.validate.field).string.max_len`;
  - regra de negócio: CEL com `id` e `message` em PT-BR (ADR 0074).
- Ids de agregado: `string.uuid`. **Id de usuário: `pattern: "^[0-9]+$"` e `max_len: 64`**, porque é o `sub` do Zitadel (ADR 0095).
- Nunca reaproveite nem renumere um campo. Para remover, use `reserved`. O `buf breaking` confere (ADR 0075).

## 3. Confira o contrato

```
pnpm exec nx run-many -t lint-proto generate test -p contracts
```

Se criou uma regra nova, acrescente um teste em `src/validation/index.test.ts` (TS) e em `validate_test.go` (Go). Se a regra padrão não tem tradução, acrescente a mensagem em `src/validation/index.ts`.

## 4. Ligue no serviço

- **TS:** um método novo no handler (`entrypoints/connect/<serviço>.handler.ts`); o tipo `ServiceImpl` acusa o que falta. Siga a skill `add-use-case-ts`.
- **Go:** um método novo no handler de `internal/entrypoint/rpc/`; o compilador acusa o que falta (a interface `…ServiceHandler` gerada). Siga a skill `add-use-case-go`.

## 5. Commit

Um commit para o contrato (`feat(contracts): add <Rpc>`) e outro para o serviço.
