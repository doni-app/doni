---

status: aceita
date: 2026-12-10
---

# Publicar eventos pela outbox, com Debezium

## Contexto e problema

Um serviço precisa salvar uma mudança no seu banco e publicar o evento correspondente no Kafka sem perder nenhum dos dois, mesmo se cair no meio.

## Opções consideradas

- Debezium no Kafka Connect do Strimzi, com o Outbox Event Router
- Debezium Server
- Leitor da outbox por polling

## Decisão

Escolhida: **Debezium no Kafka Connect do Strimzi, com o Outbox Event Router**. Cada serviço só grava na tabela outbox, na mesma transação. É um cluster Connect com um conector (YAML no Git) por database, para as 4 linguagens, e é o modo mais documentado.

### Consequências

- Bom: mudança e evento são gravados juntos, ou nenhum dos dois.
- Bom: nenhum serviço fala com o Kafka para publicar.
- Ruim: cada conector abre um replication slot no Postgres. Se o conector parar, o Postgres guarda todo o WAL esperando por ele, e o disco enche.

## Mais informações

- **Edição (2026-12-16):** a imagem do Kafka Connect (`infra/kafka/connect/Dockerfile`) é a do Strimzi com o plugin do Debezium para Postgres, conferido pelo SHA-256. Os conectores são `KafkaConnector` em YAML, um por database, e entram com o serviço que publica. No Postgres, o usuário `debezium` tem permissão de replicação.

- Desde o primeiro dia: alerta para o atraso de cada slot (métricas do CloudNativePG) e um teto com `max_slot_wal_keep_size`. Passado o teto, o slot é descartado e o conector precisa refazer a leitura completa.
- O CloudNativePG suporta replicação lógica, então funciona.
- A tabela outbox fica num pacote compartilhado ([0022](0022-sql-primeiro-e-migracoes-com-atlas.md)).
