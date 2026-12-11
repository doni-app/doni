---

status: aceita
date: 2026-12-11
---

# Um repositório por agregado; o `save` grava o agregado e a outbox na mesma transação

## Contexto e problema

Um comando altera o estado e publica eventos pela outbox ([0020](0020-outbox-com-debezium.md)). Era preciso decidir quem abre a transação e se um comando pode alterar vários agregados de uma vez.

## Fatores da decisão

- A regra clássica do DDD: um comando altera um agregado por transação.
- Agregados em serviços diferentes nunca compartilham transação, porque cada serviço tem o seu banco ([0021](0021-postgresql-com-cloudnativepg.md)). Esses casos são resolvidos pelo Temporal ou por eventos.
- Há casos reais, dentro de um mesmo serviço, em que vários agregados precisam mudar juntos.

## Opções consideradas

- Um agregado por transação, com o `save` cuidando da outbox, e Unit of Work como exceção declarada
- Um agregado por transação, sem exceção
- Unit of Work como padrão

## Decisão

Escolhida: **um repositório por agregado, e o `save` abre a transação** e grava o agregado e os eventos de integração na outbox (é ali que fica o tradutor do [0049](0049-eventos-de-dominio-e-de-integracao.md)). O caso de uso não vê transações.

```ts
async save(campaign: Campaign) {
  await this.db.transaction(async (tx) => {
    await tx.insert(campaigns).values(toRow(campaign)).onConflictDoUpdate(/* … */);
    await tx.insert(outbox).values(campaign.pullEvents().flatMap(toIntegrationEvent));
  });
}
```

**Exceção declarada:** o `service-kit` ([0061](0061-kits-compartilhados-dos-servicos.md)) oferece uma porta `UnitOfWork`, que só pode ser usada dentro de um mesmo serviço, com um comentário no caso de uso explicando por quê. Casos conhecidos, ambos no inventory:

- **Montar um kit**: o saldo de vários itens baixa junto com a criação do kit.
- **Transferir estoque entre entidades**: o saldo de uma entidade baixa e o de outra sobe, sem sumir nem duplicar nada.

Nos dois, a alternativa é um agregado maior (todo o estoque de uma entidade). A escolha entre Unit of Work e agregado maior fica para o marco do estoque (M2).

### Consequências

- Bom: na maioria dos casos de uso, a transação é invisível e sempre inclui a outbox.
- Bom: a exceção fica visível no código e na revisão.
- Ruim: um comando que parece precisar de dois agregados obriga a repensar as fronteiras ou a usar um evento.

### Como confirmar

- Revisão de PR: todo uso de `UnitOfWork` tem o comentário com o motivo e fica dentro de um serviço.

## Mais informações

- Quando a regra cruza registros sem precisar alterá-los (por exemplo, o voluntário não pode estar em dois turnos ao mesmo tempo), basta uma checagem com uma restrição no banco, sem Unit of Work ([0047](0047-cqrs-leve-dentro-do-servico.md)).
