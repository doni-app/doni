# volunteer

Voluntariado: turnos, inscrições, termo de adesão e horas.

- **Linguagem:** TypeScript (NestJS) ([ADR 0015](../../docs/adr/0015-quatro-linguagens-por-etapas.md)).
- **Estilo:** script de transação, sem `domain/`: o caso de uso trabalha direto pelas portas ([ADR 0045](../../docs/adr/0045-ddd-tatico-onde-ha-regra.md)).
- **Primeiro caso de uso:** M7. Até lá é um esqueleto: sobe, responde `/livez` e `/readyz` e tem o banco com as tabelas do kit.

## Ligações

Do [mapa de contextos](../../docs/arquitetura/mapa-de-contextos.md):

- **Publica** em `doni.volunteer.v1`, pela outbox. Quem escuta: reputation, notification.
- **Escuta:** organization, logistics.

## Como começar

O modelo para copiar é o `apps/identity`. As skills em `.agents/skills/` têm o passo a passo:

- `add-use-case-ts`: comando ou consulta, do domínio ao módulo Nest;
- `add-rpc`: o primeiro RPC (o contrato nasce em `libs/contracts/proto/doni/volunteer/v1/`);
- `add-migration`: tabela, coluna ou índice novo.

```
pnpm exec nx run-many -t lint typecheck test build -p volunteer
pnpm exec nx run volunteer:db:diff --name=<o_que_mudou>
```
