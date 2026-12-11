---

status: aceita
date: 2026-12-11
---

# Sem event sourcing; histórico em tabelas só de inserção

## Contexto e problema

Ser orientado a eventos (avisar os outros do que aconteceu, [0016](0016-kafka-como-barramento-de-eventos.md)) é diferente de event sourcing (guardar o estado como uma lista de eventos e recalculá-lo). Era preciso decidir se algum serviço guarda o estado assim.

## Fatores da decisão

- Algumas áreas precisam de histórico confiável: estoque, Pix e acesso a dados pessoais.
- A LGPD dá às pessoas o direito de pedir que os seus dados sejam apagados.

## Opções consideradas

- Não usar; estado em tabelas, com outbox, e tabelas de movimentos só de inserção onde o histórico importa
- Event sourcing em um serviço, para aprender (o inventory seria o candidato)
- Event sourcing em todos

## Decisão

Escolhida: **não usar event sourcing**. O estado fica em tabelas, e os eventos saem pela outbox ([0020](0020-outbox-com-debezium.md)). Onde o histórico importa, uma **tabela de movimentos só de inserção** (um livro-caixa):

- movimentos de estoque (`+20 entrada`, `−5 entrega`);
- Pix recebidos;
- log de acesso a dados pessoais (LGPD).

```
Estado em tabela:   estoque de fralda P = 12
Livro-caixa:        +20 entrada · −5 entrega · −3 entrega   (guardado ao lado, nunca alterado)
```

### Consequências

- Bom: quase todo o benefício do histórico, sem snapshots, versões de evento para sempre e projeções.
- Bom: o histórico de cada doação já vem do Temporal ([0018](0018-temporal-no-processo-da-doacao.md)).
- Bom: um dado pessoal numa tabela comum pode ser apagado; num evento imutável, não.

### Como confirmar

- O usuário do banco de cada serviço não tem permissão de `UPDATE` nem `DELETE` nas tabelas de livro-caixa.

## Mais informações

- **Quando rever:** se o inventory precisar reconstruir estados passados com frequência.
