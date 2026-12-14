---

status: aceita
date: 2026-12-11
---

# Configuração só por variáveis de ambiente, conferidas na partida

## Contexto e problema

Cada serviço precisa saber onde estão o banco, o Kafka e o coletor do OTel, com valores diferentes por ambiente.

## Opções consideradas

- Só variáveis de ambiente
- Arquivos de configuração (YAML) por ambiente

## Decisão

Escolhida: **só variáveis de ambiente**, conferidas na partida: se faltar uma, o serviço não sobe e diz qual faltou.

- Nomes padrão: `PORT`, `DATABASE_URL`, `KAFKA_BROKERS`, e os `OTEL_*` oficiais do OpenTelemetry.
- Cada serviço tem um `.env.example` no git e um `.env` fora dele.
- Uma porta só, **8080**, para RPC e health.

### Consequências

- Bom: os segredos já chegam assim pelo External Secrets ([0028](0028-external-secrets-e-infisical.md)).
- Bom: as SDKs do OpenTelemetry já leem os `OTEL_*` sozinhas.
- Bom: erro de configuração aparece na partida, e não no primeiro pedido.
- Exceção possível: o communication pode abrir a 9090 para gRPC ([0094](0094-grpc-no-communication.md)).
