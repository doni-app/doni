---

status: aceita
date: 2026-12-11
---

# Convenções de nomes no código

## Contexto e problema

Quatro linguagens, contratos em Protobuf e um banco por serviço. Sem uma convenção, o mesmo conceito ganha nomes diferentes em cada serviço, e quem lê precisa adivinhar.

## Opções consideradas

- Uma tabela de convenções: igual em tudo o que é contrato ou banco, e o costume de cada linguagem no resto
- Cada serviço decide

## Decisão

Escolhida: **a tabela de convenções abaixo**.

### Iguais em todas as linguagens

| O quê                  | Padrão                                            | Exemplo                                                                         |
| ---------------------- | ------------------------------------------------- | ------------------------------------------------------------------------------- |
| Comando                | verbo + coisa                                     | `PublishCampaign`, `AcceptDonation`                                             |
| Consulta               | `Get` (um), `List` (vários), `Search` (busca)     | `GetCampaignPage`, `ListDonations`                                              |
| RPC                    | o mesmo nome do caso de uso                       | `rpc PublishCampaign(PublishCampaignRequest) returns (PublishCampaignResponse)` |
| Serviço e pacote proto | `<Contexto>Service` em `doni.<contexto>.v1`       | `CampaignService` em `doni.campaign.v1`                                         |
| Evento                 | coisa + verbo no passado                          | `CampaignPublished`, `DonationAccepted`                                         |
| Tipo CloudEvents       | pacote + evento                                   | `doni.campaign.v1.CampaignPublished`                                            |
| Tópico Kafka           | `doni.<contexto>.v1`                              | `doni.campaign.v1` ([0009](0009-formato-dos-eventos.md))                        |
| Porta                  | o papel, sem prefixo `I`                          | `CampaignRepository`, `Clock`, `CampaignPageReader`                             |
| Adaptador              | tecnologia + porta                                | `PostgresCampaignRepository`, `SystemClock`                                     |
| Workflow e activity    | `<Coisa>Workflow`; activity é um verbo            | `DonationWorkflow`, `ReceiveStock`                                              |
| Tabela e coluna        | snake_case; tabela no plural                      | `campaigns`, `stock_movements`, `created_at`                                    |
| Ids                    | um tipo por agregado ([0051](0051-ids-uuidv7.md)) | `CampaignId`                                                                    |

### O costume de cada linguagem

| O quê             | TypeScript                        | Go                                                           | Rust                                 | Elixir                            |
| ----------------- | --------------------------------- | ------------------------------------------------------------ | ------------------------------------ | --------------------------------- |
| Arquivo           | `publish-campaign.ts`             | `accept_donation.go`                                         | `schedule_collection.rs`             | `send_message.ex`                 |
| Caso de uso       | `class PublishCampaign`           | `type AcceptDonation struct`                                 | `struct ScheduleCollection`          | `defmodule …Commands.SendMessage` |
| Executar          | `execute(input)`                  | `Execute(ctx, in)`                                           | `execute(&self, input)`              | `execute(input)`                  |
| Entrada e saída   | `PublishCampaignInput` / `Output` | `AcceptDonationInput` / `Output`                             | `ScheduleCollectionInput` / `Output` | `SendMessage.Input` / `Output`    |
| Porta             | `interface`                       | `interface`                                                  | `trait`                              | behaviour com `@callback`         |
| Adaptador         | `PostgresCampaignRepository`      | `postgres.DonationRepository` (o pacote já diz a tecnologia) | `PostgresCollectionRepository`       | `…Postgres.MessageRepository`     |
| Id                | `CampaignId`                      | `DonationID` (siglas em maiúsculas)                          | `struct CollectionId(Uuid)`          | `@type id :: Ecto.UUID.t()`       |
| Erro de domínio   | `CampaignNotDraftError`           | `ErrDonationNotPending`                                      | `CollectionError::WindowClosed`      | `{:error, :conversation_closed}`  |
| Variável ou campo | `organizationId`                  | `organizationID`                                             | `organization_id`                    | `organization_id`                 |

Sufixos de arquivo no TypeScript, no estilo do NestJS: `.handler.ts`, `.consumer.ts`, `.repository.ts`, `.reader.ts`, `.module.ts`, `.test.ts`.

### Consequências

- Bom: o mesmo conceito tem o mesmo nome do `.proto` ao banco.
- Bom: cada linguagem continua com cara de si mesma.
- Atenção: no Elixir o tipo do id é só uma anotação; a proteção é menor que nas outras linguagens.

### Como confirmar

- `buf lint` confere os nomes dos `.proto`.
- A regra `useFilenamingConvention` do Biome confere os nomes de arquivo no TypeScript.
- Revisão de PR para o resto.

## Mais informações

- **Tipo do evento (`ce_type`):** o planejamento usava `doni.identity.UserRegistered.v1`, com a versão no fim. Ficou o nome completo da mensagem no `.proto` (`doni.identity.v1.UserRegistered`), porque quem recebe acha o tipo direto no registro do Protobuf, sem tabela de tradução, e a versão fica num lugar só (o pacote).
