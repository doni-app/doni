# payment

Pix pelo PSP de cada entidade, conciliação, fontes de recurso e prestação de contas.

- **Linguagem:** Go ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** DDD tático, com os agregados em `domain/` ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M6. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.payment.v1`, pela outbox. Quem escuta: campaign, inventory, reputation, notification.
- **Escuta:** organization, inventory (`DistributionDelivered`).
- **Chama** beneficiary: `GetNominalList` (com motivo).
- **Fora do Doni:** PSP Pix da entidade, pela porta `PixGateway` (um adapter por PSP).

## Como começar

O modelo para copiar é o `apps/notification`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-go`: comando ou consulta, do domínio ao `app.Run`;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/payment/v1/`);
- `add-event-consumer`: reagir a um evento de outro serviço;
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint test build -p payment
pnpm exec nx run payment:db:diff --name=<o_que_mudou>
```
