---

status: aceita
date: 2026-12-10
---

# Comandos sem barramento próprio

## Contexto e problema

Um comando é um pedido para um serviço fazer algo, com um destinatário só, feito uma vez mesmo que algo caia no meio (por exemplo, dar entrada de 2 fraldas no estoque). Era preciso decidir por onde esses pedidos passam.

## Opções consideradas

- Sem barramento próprio: o Temporal chama os serviços por ConnectRPC e as notificações reagem aos eventos do Kafka
- RabbitMQ 4
- Filas do Kafka (share groups)

## Decisão

Escolhida: **sem barramento próprio**, porque é uma peça a menos para operar.

### Consequências

- Bom: menos infraestrutura no piloto.
- Atenção: todo serviço chamado precisa ser idempotente (repetir não pode duplicar).

## Mais informações

- `ReceiveStock` e `DeductStock` são activities do Temporal que chamam o inventory por ConnectRPC, idempotentes pela referência.
- `SendVerificationCode`: o identity chama o notification por ConnectRPC.
- `SendInvitation` reage ao evento `InvitationSent`.
- `SendDirect` é uma activity do `OrganizationVerificationWorkflow`.
- **Quando rever:** notificações em massa com prioridade, tarefas pesadas acumulando ou vontade de estudar AMQP. Antes do RabbitMQ, tentar uma fila dentro do serviço (River, BullMQ, Oban) ou as filas do Kafka.
- Saiu do planejamento o RabbitMQ.
