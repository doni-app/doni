# inventory

Catálogo (categorias e subcategorias), necessidades, estoque por lote de origem, kits (receita de cesta), triagem e a entrega às famílias (M5).

- **Linguagem:** Go ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** DDD tático, com os agregados em `domain/` ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M2. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.inventory.v1`, pela outbox. Quem escuta: campaign, donation, payment, logistics, reputation, notification.
- **Escuta:** organization (`OrganizationApproved`), payment (`FundingReceived`), logistics.
- **Chama** beneficiary: `ResolveBeneficiaryRef`.
- **Responde** `GetCatalogItems`, `ReceiveStock` e `DeductStock` (activities do `DonationWorkflow`, no donation).

## Como começar

O modelo para copiar é o `apps/notification`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-go`: comando ou consulta, do domínio ao `app.Run`;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/inventory/v1/`);
- `add-event-consumer`: reagir a um evento de outro serviço;
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint test build -p inventory
pnpm exec nx run inventory:db:diff --name=<o_que_mudou>
```
