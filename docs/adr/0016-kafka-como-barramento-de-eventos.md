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

## Mais informações

- **Edição (2026-12-16):** no ambiente local, Strimzi 1.3.1 com um nó KRaft no Kafka 4.3.2, e criação automática de tópicos desligada: cada serviço declara os seus tópicos (`KafkaTopic`). Os testes usam o `apache/kafka-native` 4.4.0, que só entra no cluster com o Strimzi 1.4.0.
- **Edição (2026-12-18):** Strimzi 1.4.0 e Kafka 4.4.0 no ambiente local, a mesma versão dos testes. A ordem da atualização:
  1. As CRDs do chart novo (`helm show crds … | kubectl apply --server-side --force-conflicts -f -`). O Helm não atualiza CRDs sozinho.
  2. O operador (`STRIMZI_CHART`).
  3. A `version` do Kafka e do Connect, com a imagem do Connect na mesma versão.
  4. A `metadataVersion`, só com tudo saudável: depois dela, não dá para voltar à versão anterior.

  Num ambiente local que ainda está no 1.3.1, o mais simples é `mise run dev --reset --seed`.
