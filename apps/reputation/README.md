# reputation

O livro de transparência com hash encadeado (M5), e depois avaliações, nota, denúncia e moderação (M7).

- **Linguagem:** Go ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** script de transação, sem `domain/`: o caso de uso trabalha direto pelas portas ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M5. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.reputation.v1`, pela outbox. Quem escuta: notification.
- **Escuta:** organization, inventory (`StockChanged`), donation, logistics, payment, campaign, volunteer.
- **Fora do Doni:** Repositório Git público, onde publica as raízes diárias do livro.

## Como começar

O modelo para copiar é o `apps/notification`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-go`: comando ou consulta, do domínio ao `app.Run`;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/reputation/v1/`);
- `add-event-consumer`: reagir a um evento de outro serviço;
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint test build -p reputation
pnpm exec nx run reputation:db:diff --name=<o_que_mudou>
```
