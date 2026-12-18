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

- Desde o primeiro dia: alerta para o atraso de cada slot (métricas do CloudNativePG) e um teto com `max_slot_wal_keep_size`. Passado o teto, o slot é descartado e o conector para.
- O CloudNativePG suporta replicação lógica, então funciona.
- A tabela outbox fica num pacote compartilhado ([0022](0022-sql-primeiro-e-migracoes-com-atlas.md)).
- **Edição (2026-12-18):** o conector grava uma mensagem no WAL do próprio banco a cada 10 s (`heartbeat.action.query` com `pg_logical_emit_message`). O slot só anda quando o Debezium recebe algo daquele banco, e o WAL é um só para o servidor. No cluster local, o `identity` ficou um dia quase parado, o WAL andou 3,4 GB por causa dos outros bancos e o slot foi descartado. A mensagem não vira tabela nem evento. A alternativa era uma tabela de heartbeat em cada serviço, com migração e permissão de escrita.
- **Se um slot se perder** (`wal_status = lost` em `pg_replication_slots`):
  1. Pare o conector: `spec.state: stopped` no `KafkaConnector`.
  2. Zere o offset: `DELETE /connectors/<serviço>-outbox/offsets`, na API do Connect.
  3. Apague o slot: `SELECT pg_drop_replication_slot('debezium_<serviço>')`.
  4. Volte o conector para `running`. Ele cria o slot de novo e publica dali em diante.

  Os eventos gravados entre a perda e a volta continuam na outbox, mas não são publicados, porque o conector não copia linhas antigas (`snapshot.mode: no_data`). Republicar esse intervalo ainda não tem procedimento testado; fica para antes do teste na nuvem.
- **Pendente, antes do teste na nuvem:** apagar as linhas antigas da outbox. Hoje a tabela só cresce.
