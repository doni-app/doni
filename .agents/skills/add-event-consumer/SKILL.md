---

name: add-event-consumer
description: Faz um serviço Go do Doni reagir a um evento de integração de outro serviço (Kafka), com inbox, tentativas e DLQ do kit. Use quando pedirem para um serviço "ouvir", "consumir" ou "reagir" a um evento (UserRegistered, DonationAccepted…), ou quando um evento publicado não tiver efeito no serviço que devia reagir (tipo sem handler é ignorado).
---

# Consumir um evento num serviço Go

O modelo é o `apps/notification`, que consome o `UserRegistered` do identity: `internal/entrypoint/kafka/identity_events.go`. O kit TypeScript ainda não tem consumidor; esta skill é só para Go.

Quem publica não muda nada: o evento sai pela outbox (ADR 0020). Se o evento ainda não existe, ele nasce no serviço dono, em `libs/contracts/proto/doni/<serviço>/v1/events.proto` (skill `add-rpc` para o fluxo do contrato), sem dado pessoal (ADR 0049).

## 1. Contrato

- Em `libs/contracts/asyncapi.yaml`, acrescente a operação `receive` do serviço que vai consumir (ex.: `notificationReceivesIdentityEvents`). Rode `pnpm exec nx run contracts:validate-asyncapi`.

## 2. Caso de uso

- O evento dispara um **comando** comum (skill `add-use-case-go`). Ele não sabe que veio do Kafka.
- **Tem que ser idempotente.** A inbox do kit ignora o mesmo `ce_id`, mas o mesmo fato pode chegar com outro id (o seed rodando de novo, um replay). Decida o que é "já feito" e devolva sucesso sem mudar nada (ex.: `ErrWelcomeAlreadyExists` → `Created: false`).

## 3. Handler (`internal/entrypoint/kafka/`)

- Um arquivo por serviço de origem: `<origem>_events.go`, com a constante do tópico (`doni.<origem>.v1`), a struct `UseCases` e `Handlers(uc) map[string]consumer.Handler`.
- A chave é o `ce_type`, o nome completo da mensagem no `.proto` (ADR 0053): `typeOf(&identityv1.UserRegistered{})`.
- O handler só traduz: `consumer.Decode(m, &e)`, converte os campos para os tipos do domínio e chama `Execute`.
- Classifique o erro (ADR 0078):
  - não decodifica, campo inválido, erro de regra do domínio → **permanente**, vai direto para a DLQ. Envolva com `consumer.Permanent(err)`; o kit já trata o `Decode` e os erros do `domainerr`.
  - banco fora, timeout → devolva o erro: o kit tenta de novo (até três tentativas, com espera entre elas) e depois manda para a DLQ.
- O `ctx` traz a transação da inbox: o caso de uso grava na mesma transação. Não abra outra.

## 4. Ligação (`internal/app/app.go`)

- Se é o primeiro consumidor do serviço (um esqueleto), traga do `apps/notification`: `KAFKA_BROKERS` na `Config`, o `consumer.New`, o `events.Check()` no health, as duas goroutines (consumidor e servidor) no `Run`, e a `inbox.sql` do kit no `db:schema`, seguida de `db:diff --name=add_inbox`.
- Ponha o tópico em `consumer.Options.Topics` e o caso de uso em `kafka.Handlers(kafka.UseCases{…})`. Um consumidor por serviço, com o nome do serviço como grupo.
- Tópico novo também entra no `Overrides` (os testes usam um tópico por teste).

## 5. Testes

- **Handler** (`<origem>_events_test.go`): sem Kafka. Monte um `consumer.Message` com o payload e um caso de uso falso; cubra o caminho feliz, payload que não decodifica (permanente), campo inválido (permanente) e erro qualquer (não permanente, `consumer.IsPermanent`).
- **Serviço inteiro** (`internal/app/app_test.go`): `kittest.Kafka`, `kittest.Postgres` com as migrações e `app.Run`. Publique com `kittest.CloudEvent` + `kittest.Produce` e espere o efeito no banco. Inclua o evento duplicado e um evento que vai para a DLQ.

## 6. Confira e faça commit

```
pnpm exec nx run-many -t lint test -p <serviço> contracts
```

Commit do contrato separado do serviço: `feat(contracts): …` e `feat(<serviço>): consume <Evento>`.
