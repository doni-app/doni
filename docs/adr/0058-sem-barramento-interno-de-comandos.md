---

status: aceita
date: 2026-12-11
---

# Sem barramento interno de comandos: o entrypoint chama o caso de uso direto

## Contexto e problema

Bibliotecas como o `@nestjs/cqrs` oferecem um `CommandBus`: em vez de chamar o caso de uso, o código manda um comando para o barramento, que encontra quem o trata.

## Opções consideradas

- Sem barramento: o entrypoint chama o caso de uso direto
- `@nestjs/cqrs` (`CommandBus`, `QueryBus`)

## Decisão

Escolhida: **sem barramento**. O entrypoint chama o caso de uso direto. O que um barramento costuma oferecer (rastreio, log, métricas em todos os casos de uso) já vem da interface comum e do `instrumented(...)` ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)).

```ts
await this.publishCampaign.execute({ campaignId: id });
```

### Consequências

- Bom: "ir para a definição" leva direto ao código do caso de uso.
- Bom: igual em Go, Rust e Elixir, que não têm um equivalente.
- Não confundir com o CQRS do [0047](0047-cqrs-leve-dentro-do-servico.md), que separa comandos e consultas sem precisar de barramento.
