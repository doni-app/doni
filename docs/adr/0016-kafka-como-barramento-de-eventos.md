---

status: aceita
date: 2026-12-10
---

# Usar Kafka (KRaft) como barramento de eventos

## Contexto e problema

Os serviços avisam uns aos outros o que aconteceu por eventos. Era preciso escolher o barramento, no computador dos devs e na produção.

## Opções consideradas

- Kafka em todo lugar (KRaft): Strimzi no cluster e `apache/kafka-native` no computador
- Kafka na produção + Redpanda no computador
- Redpanda
- NATS JetStream

## Decisão

Escolhida: **Kafka em todo lugar**, porque é o mesmo programa no computador e na produção, e o padrão do mercado.

### Consequências

- Bom: um serviço novo pode reler eventos antigos e montar os seus dados.
- Saiu do planejamento o Redpanda no ambiente local.
