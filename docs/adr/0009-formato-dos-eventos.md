---

status: aceita
date: 2026-12-10
---

# Eventos em Protobuf, com envelope CloudEvents e documentação AsyncAPI

## Contexto e problema

Os serviços publicam no Kafka o que aconteceu ([0016](0016-kafka-como-barramento-de-eventos.md)). Era preciso decidir o formato das mensagens, o envelope e como documentar os tópicos.

## Opções consideradas

- Protobuf + CloudEvents (envelope nos headers do Kafka) + AsyncAPI
- JSON Schema + AsyncAPI
- Avro + Schema Registry

## Decisão

Escolhida: **Protobuf + CloudEvents nos headers do Kafka + AsyncAPI para documentar os tópicos**, porque usa os mesmos tipos gerados dos contratos ([0006](0006-protobuf-e-buf-para-contratos.md)). O rastreio passa pelo header `traceparent`.

### Consequências

- Bom: um evento é um tipo gerado como qualquer outro, com `buf breaking` no CI.
- Bom: o rastreio de uma doação atravessa os serviços pelo `traceparent` ([0031](0031-opentelemetry-e-grafana-lgtm.md)).

## Mais informações

- Um tópico por contexto: `doni.<contexto>.v1` (por exemplo, `doni.donation.v1`).
- A chave da mensagem é o id do agregado, para que os eventos de um mesmo agregado cheguem em ordem.
- Cada serviço grava os eventos na sua tabela outbox ([0020](0020-outbox-com-debezium.md)).
