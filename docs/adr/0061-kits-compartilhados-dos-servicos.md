---

status: aceita
date: 2026-12-11
---

# Kits compartilhados dos serviços: `service-kit-ts` e `service-kit-go`

## Contexto e problema

Todos os serviços de uma linguagem precisam das mesmas peças: a interface comum dos casos de uso, o `Result`, os ids tipados, o tradutor de erros, a tabela outbox. Copiar em cada serviço gera divergência.

## Opções consideradas

- `libs/service-kit-ts` e `libs/service-kit-go`
- `libs/shared/...`
- `libs/core-ts` e `libs/core-go`

## Decisão

Escolhida: **`libs/service-kit-ts` e `libs/service-kit-go`**. O nome também é o escopo dos commits (`feat(service-kit-ts): add Result`).

Conteúdo:

- interface comum dos casos de uso e o `instrumented(...)` (rastreio, log e métricas) ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md));
- `Result` e o erro de domínio base ([0056](0056-erros-como-valor.md));
- ids tipados com UUIDv7 ([0051](0051-ids-uuidv7.md));
- tradutor de erro → código ConnectRPC;
- esquema da tabela outbox ([0022](0022-sql-primeiro-e-migracoes-com-atlas.md));
- porta `UnitOfWork` ([0055](0055-repositorio-e-transacao-por-agregado.md)).

### Consequências

- Bom: uma correção no kit vale para todos os serviços da linguagem.
- Atenção: o kit não pode virar gaveta de tudo. Entra só o que todos os serviços usam.
- Rust e Elixir ganham o kit deles nos seus marcos (M4 e M7).

## Mais informações

- Os pacotes são criados quando o primeiro serviço de cada linguagem começar.
- Cada peça entra no kit junto com o primeiro serviço que a usa, com um teste. No TS, o consumidor Kafka (inbox, tentativas e DLQ, [0078](0078-consumo-de-eventos-com-inbox-e-dlq.md)) e o `UnitOfWork` ficam de fora até um serviço TS precisar: no M0 só o notification (Go) consome eventos, e o primeiro uso do `UnitOfWork` é no inventory (Go, M2).
- No Go, a porta `UnitOfWork` chegou antes do inventory: o consumidor do Kafka já precisa pôr a inbox e o caso de uso numa transação só ([0078](0078-consumo-de-eventos-com-inbox-e-dlq.md)). As duas coisas usam o mesmo mecanismo, a transação levada no `context` (`postgres.Transactor`).
- No Go, só `domainerr` e `id` podem entrar no `domain/` dos serviços; o `depguard` confere. Os pacotes do kit estão no [guia do Go](../linguagens/go.md#o-kit).
- No TS, só a pasta `nest/` do kit importa o Nest. As outras (`result`, `ids`, `use-case`…) servem ao `domain/` e à `application/` sem trazer framework ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)).
- Licença MIT, como os outros pacotes compartilhados ([0041](0041-licenca-agpl-e-mit.md)).
