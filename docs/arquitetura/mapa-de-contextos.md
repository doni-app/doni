# Mapa de contextos

Quem é dono de quê e quem depende de quem entre os serviços do Doni. Ver o [ADR 0044](../adr/0044-glossario-e-mapa-de-contextos.md) e o [glossário](glossario.md).

Cada serviço é um contexto, com banco próprio ([ADR 0021](../adr/0021-postgresql-com-cloudnativepg.md)). Entre eles há três tipos de ligação:

- **Chamada** (ConnectRPC ou gRPC): pedido síncrono a um serviço.
- **Activity do Temporal**: o workflow chama outro serviço por ConnectRPC, com retentativas; quem recebe é idempotente ([ADR 0017](../adr/0017-comandos-sem-barramento-proprio.md)).
- **Evento** (Kafka): o serviço publica no seu tópico `doni.<contexto>.v1`; quem quiser escuta ([ADR 0009](../adr/0009-formato-dos-eventos.md)).

## Visão geral

Linhas cheias são chamadas e activities; linhas tracejadas são os principais eventos.

```mermaid
flowchart LR
  subgraph ext[Fora do Doni]
    zitadel[Zitadel]
    psp[PSP Pix da entidade]
    brasilapi[BrasilAPI · Receita]
    openfga[OpenFGA]
  end

  identity[identity]
  organization[organization]
  beneficiary[beneficiary]
  inventory[inventory]
  donation[donation]
  logistics[logistics]
  payment[payment]
  campaign[campaign]
  volunteer[volunteer]
  communication[communication]
  notification[notification]
  reputation[reputation]
  search[busca]

  identity --> zitadel
  identity -->|SendVerificationCode| notification
  organization -->|GetUser| identity
  organization --> brasilapi
  organization -->|SendDirect · activity| notification
  donation -->|GetCatalogItems| inventory
  donation -->|ReceiveStock / DeductStock · activity| inventory
  donation -->|CreateCollection / CancelCollection · activity| logistics
  inventory -->|ResolveBeneficiaryRef| beneficiary
  campaign -->|GetPublicProfile| beneficiary
  payment -->|GetNominalList · com motivo| beneficiary
  payment --> psp

  organization -. OrganizationApproved .-> inventory
  organization -. OrganizationApproved .-> donation
  organization -. OrganizationApproved .-> campaign
  logistics -. Collection* .-> donation
  payment -. PixTransferReceived .-> campaign
  payment -. FundingReceived .-> inventory
  donation -. Donation* .-> campaign
  donation -. Donation* .-> reputation
  inventory -. DistributionDelivered .-> payment
  inventory -. StockChanged .-> reputation
  organization -. Invitation* / Member* .-> communication
  donation -. DonationAccepted .-> communication
```

Quase todos os serviços também consultam o **OpenFGA** antes de responder "pode?" ([ADR 0019](../adr/0019-openfga-para-permissoes.md)), e o **notification** escuta cerca de 40 eventos para avisar as pessoas. Essas ligações ficaram fora do desenho para ele continuar legível.

## Relações

### Chamadas e activities

| Quem chama   | Quem responde | O quê                                                                               | Tipo de relação                                                                                                      |
| ------------ | ------------- | ----------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| donation     | inventory     | `GetCatalogItems`, `ReceiveStock`, `DeductStock` (activities do `DonationWorkflow`) | **Cliente e fornecedor**: o inventory define o contrato; o donation se adapta.                                       |
| donation     | logistics     | `CreateCollection`, `CancelCollection` (activities)                                 | Cliente e fornecedor.                                                                                                |
| inventory    | beneficiary   | `ResolveBeneficiaryRef`                                                             | **Serviço aberto com acesso controlado**: o beneficiary publica o contrato, confere a permissão e registra o acesso. |
| campaign     | beneficiary   | `GetPublicProfile` (sem dados pessoais)                                             | Serviço aberto.                                                                                                      |
| payment      | beneficiary   | `GetNominalList` (com motivo, gera registro de acesso)                              | Serviço aberto com acesso controlado.                                                                                |
| organization | identity      | `GetUser`                                                                           | Cliente e fornecedor.                                                                                                |
| identity     | notification  | `SendVerificationCode` (o código não passa pelo Kafka)                              | Cliente e fornecedor.                                                                                                |
| organization | notification  | `SendDirect` (activity do `OrganizationVerificationWorkflow`)                       | Cliente e fornecedor.                                                                                                |

### Sistemas de fora

Cada sistema de fora fica atrás de uma porta e de um adapter. É a **camada anticorrupção**: o nosso modelo não se contamina com o modelo deles ([ADR 0059](../adr/0059-facade-so-dentro-de-adapter.md)).

| Serviço      | Sistema de fora                       | Porta                             |
| ------------ | ------------------------------------- | --------------------------------- |
| identity     | Zitadel                               | `IdentityProvider`                |
| organization | BrasilAPI (Receita Federal)           | consulta de CNPJ                  |
| payment      | PSP Pix de cada entidade              | `PixGateway` (um adapter por PSP) |
| notification | Expo Push, e-mail, WhatsApp Cloud API | um adapter por canal              |
| logistics    | OpenStreetMap / MapLibre              | mapas e rotas                     |
| reputation   | Repositório Git público               | publicação das raízes diárias     |

### Eventos

Quem escuta um evento de outro contexto traduz para a sua própria língua (camada anticorrupção). Por exemplo, o campaign transforma `PixTransferReceived` numa `CampaignContribution`.

| Tópico                  | Publica       | Principais ouvintes                                                                                   |
| ----------------------- | ------------- | ----------------------------------------------------------------------------------------------------- |
| `doni.identity.v1`      | identity      | organization, notification                                                                            |
| `doni.organization.v1`  | organization  | inventory, donation, campaign, payment, volunteer, communication, reputation, notification, logistics |
| `doni.beneficiary.v1`   | beneficiary   | donation, campaign                                                                                    |
| `doni.inventory.v1`     | inventory     | campaign, donation, payment, logistics, reputation, notification                                      |
| `doni.donation.v1`      | donation      | campaign, communication, reputation, notification, logistics                                          |
| `doni.logistics.v1`     | logistics     | donation, inventory, volunteer, reputation, notification                                              |
| `doni.payment.v1`       | payment       | campaign, inventory, reputation, notification                                                         |
| `doni.campaign.v1`      | campaign      | reputation, notification                                                                              |
| `doni.volunteer.v1`     | volunteer     | reputation, notification                                                                              |
| `doni.communication.v1` | communication | notification                                                                                          |
| `doni.reputation.v1`    | reputation    | notification                                                                                          |

O serviço de **busca** (`search`, em Go) escuta os tópicos de organization, inventory e campaign para manter o índice do Meilisearch ([ADR 0024](../adr/0024-meilisearch-para-busca.md)).

Nenhum evento leva dados pessoais de pessoa física, só ids ([ADR 0049](../adr/0049-eventos-de-dominio-e-de-integracao.md)).

## Processos (Temporal)

| Workflow                           | Dono         | O que conduz                                                                                                                       |
| ---------------------------------- | ------------ | ---------------------------------------------------------------------------------------------------------------------------------- |
| `DonationWorkflow`                 | donation     | Aceite em 48 h, cria a coleta, espera a conferência, comanda a entrada no estoque e conclui quando os itens saem para as famílias. |
| `OrganizationVerificationWorkflow` | organization | Consulta a Receita, aplica as regras, espera a decisão do admin e lembra a cada 3 dias.                                            |
| `PixChargeWorkflow`                | payment      | Expira a cobrança em 1 h se não for paga e roda a conciliação diária com o extrato do PSP.                                         |

## Pontos em aberto

- **Dono da distribuição.** Uma parte do planejamento põe a entrega às famílias no inventory (`DeliverToFamily`); outra, no donation (`PrepareDistribution`, `DeliverToBeneficiary`). Decidir no marco da distribuição (M5).
- **Transferência de estoque entre entidades** (inventory): dois saldos mudam juntos. Unit of Work ou agregado maior, no marco do estoque (M2) ([ADR 0055](../adr/0055-repositorio-e-transacao-por-agregado.md)).
