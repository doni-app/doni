---

status: aceita
date: 2026-12-11
---

# Consumo de eventos: inbox, três tentativas e DLQ

## Contexto e problema

O Kafka e o Debezium ([0020](0020-outbox-com-debezium.md)) entregam cada evento **pelo menos uma vez**: o mesmo evento pode chegar duas vezes. Um handler também pode falhar. Faltava a regra comum para os consumidores das quatro linguagens.

## Opções consideradas

- Repetição: tabela `inbox` no kit, na mesma transação do caso de uso; ou cada handler idempotente por conta própria
- Falha: três tentativas no processo e depois a DLQ; ou tópicos de nova tentativa por atraso e depois a DLQ

## Decisão

Escolhida: **inbox no kit** e **três tentativas no processo (1 s, 5 s, 30 s), depois o tópico `doni.dlq.<serviço>`**.

```
evento ─▶ BEGIN
          INSERT INTO inbox(event_id) … ON CONFLICT DO NOTHING
          já existia? ──sim──▶ ROLLBACK, confirma ao Kafka
               │não
          caso de uso
          COMMIT ─▶ confirma ao Kafka
```

### Consequências

- Bom: a idempotência não depende de cada dev acertar.
- Bom: a inbox fica no kit, ao lado da outbox, com o mesmo padrão.
- Bom: um evento com problema não trava o tópico.
- Atenção: um alerta avisa quando a DLQ recebe algo, e alguém precisa olhar.

## Mais informações

- O consumidor fica no kit de cada linguagem ([0061](0061-kits-compartilhados-dos-servicos.md)). O serviço só escreve o handler.
- Vão direto para a DLQ, sem as três tentativas, os erros que repetir não resolve: erro de domínio, evento que não decodifica e evento sem o envelope (`ce_id`, `ce_type`). As tentativas ficam para o que pode passar sozinho, como o banco fora do ar.
- Na DLQ vai a mensagem original, com os headers originais e mais `doni_dlq_topic`, `doni_dlq_partition`, `doni_dlq_offset`, `doni_dlq_attempts` e `doni_dlq_error` (o `Code` do erro de domínio ou a mensagem do erro).
- A tabela é `inbox (event_id uuid PRIMARY KEY, topic text, received_at timestamptz)`. O `event_id` é o header `ce_id`.
