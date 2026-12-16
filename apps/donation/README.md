# donation

A doação de itens, do pedido ao recebimento: sacola, aceite, recusa e aceite parcial, e o `DonationWorkflow` no Temporal, que vira a linha do tempo.

- **Linguagem:** Go ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** DDD tático, com os agregados em `domain/` ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M3. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.donation.v1`, pela outbox. Quem escuta: campaign, communication, reputation, notification, logistics.
- **Escuta:** organization (`OrganizationApproved`), beneficiary, inventory, logistics (`Collection*`).
- **Chama** inventory: `GetCatalogItems`, `ReceiveStock`, `DeductStock` (activities).
- **Chama** logistics: `CreateCollection`, `CancelCollection` (activities).
- **Fora do Doni:** Temporal (o `DonationWorkflow`).

## Como começar

O modelo para copiar é o `apps/notification`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-go`: comando ou consulta, do domínio ao `app.Run`;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/donation/v1/`);
- `add-event-consumer`: reagir a um evento de outro serviço;
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint test build -p donation
pnpm exec nx run donation:db:diff --name=<o_que_mudou>
```
