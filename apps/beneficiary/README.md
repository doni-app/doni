# beneficiary

Famílias e pessoas atendidas, o modelo pronto (Família), os atendimentos e o consentimento. Os dados pessoais ficam em campos cifrados.

- **Linguagem:** Go ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** DDD tático, com os agregados em `domain/` ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M2. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.beneficiary.v1`, pela outbox. Quem escuta: donation, campaign.
- **Responde** `ResolveBeneficiaryRef` (inventory), `GetNominalList` (payment, com motivo e registro de acesso) e `GetPublicProfile` (campaign, sem dados pessoais): serviço aberto com acesso controlado.

## Como começar

O modelo para copiar é o `apps/notification`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-go`: comando ou consulta, do domínio ao `app.Run`;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/beneficiary/v1/`);
- `add-event-consumer`: reagir a um evento de outro serviço;
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint test build -p beneficiary
pnpm exec nx run beneficiary:db:diff --name=<o_que_mudou>
```
