# search

A busca de entidades, pedidos e campanhas, com erro de digitação, sem acento e por distância. Mantém o índice do Meilisearch a partir dos eventos e não consulta o banco de ninguém (ADR 0024).

- **Linguagem:** Go ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** script de transação, sem `domain/`: o caso de uso trabalha direto pelas portas ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M3. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Não publica** eventos.
- **Escuta:** organization, inventory, campaign.
- **Fora do Doni:** Meilisearch (o índice).

## Como começar

O modelo para copiar é o `apps/notification`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-go`: comando ou consulta, do domínio ao `app.Run`;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/search/v1/`);
- `add-event-consumer`: reagir a um evento de outro serviço;
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint test build -p search
pnpm exec nx run search:db:diff --name=<o_que_mudou>
```
