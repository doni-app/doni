# organization

As entidades (ONGs, igrejas, associações): cadastro com CNPJ, análise automática e fila de revisão, equipe, convites e papéis.

- **Linguagem:** TypeScript (NestJS) ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** DDD tático, com os agregados em `domain/` ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M1. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.organization.v1`, pela outbox. Quem escuta: inventory, donation, campaign, payment, volunteer, communication, reputation, notification, logistics.
- **Escuta:** identity.
- **Chama** identity: `GetUser`.
- **Chama** notification: `SendDirect` (activity do `OrganizationVerificationWorkflow`).
- **Fora do Doni:** BrasilAPI (Receita Federal), para consultar o CNPJ.
- **Fora do Doni:** OpenFGA (papéis da equipe).

## Como começar

O modelo para copiar é o `apps/identity`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-ts`: comando ou consulta, do domínio ao módulo Nest;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/organization/v1/`);
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint typecheck test build -p organization
pnpm exec nx run organization:db:diff --name=<o_que_mudou>
```
