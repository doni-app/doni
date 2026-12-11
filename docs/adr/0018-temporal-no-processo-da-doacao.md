---

status: aceita
date: 2026-12-10
---

# Conduzir o processo da doação com Temporal

## Contexto e problema

Uma doação passa por várias etapas e serviços, com prazos de dias (por exemplo, o que fazer se a entidade não responder em 48 h). Alguém precisa saber em que etapa ela está e conduzir a sequência.

## Opções consideradas

- Temporal
- Saga coreografada (cada serviço reage aos eventos dos outros)
- DBOS

## Decisão

Escolhida: **Temporal**, porque prazos de dias e retentativas viram código Go comum.

### Consequências

- Bom: o histórico de cada doação vira a linha do tempo do app.
- Bom: o processo fica num lugar só (`DonationWorkflow`), em vez de espalhado pelos serviços.
- Atenção: as activities chamam serviços que precisam ser idempotentes ([0017](0017-comandos-sem-barramento-proprio.md)).
