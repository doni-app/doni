# campaign

Campanhas com meta e prazo, pedidos com selo Urgente, e o progresso que junta doações de itens e Pix.

- **Linguagem:** TypeScript (NestJS) ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** DDD tático, com os agregados em `domain/` ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M6. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.campaign.v1`, pela outbox. Quem escuta: reputation, notification.
- **Escuta:** organization (`OrganizationApproved`), beneficiary, inventory, donation, payment (`PixTransferReceived`, que vira `CampaignContribution`).
- **Chama** beneficiary: `GetPublicProfile` (sem dados pessoais).

## Como começar

O modelo para copiar é o `apps/identity`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-ts`: comando ou consulta, do domínio ao módulo Nest;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/campaign/v1/`);
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint typecheck test build -p campaign
pnpm exec nx run campaign:db:diff --name=<o_que_mudou>
```
