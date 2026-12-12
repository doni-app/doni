---

status: aceita
date: 2026-12-11
---

# Cliente Kafka no TS: `@platformatic/kafka`

## Contexto e problema

Os serviços TS só consomem do Kafka: publicar é pela outbox ([0020](0020-outbox-com-debezium.md)). O cliente mais conhecido, o `kafkajs`, está abandonado desde fevereiro de 2023.

## Opções consideradas

- `@platformatic/kafka`
- `@confluentinc/kafka-javascript` (sobre a librdkafka)
- `kafkajs`

## Decisão

Escolhida: **`@platformatic/kafka`**.

### Consequências

- Bom: TypeScript puro e ativo, sem compilação nativa. Roda na imagem distroless sem ajuste.
- Aceito: não usa a librdkafka, o motor usado pelo Go e pelo Rust.

## Mais informações

- Versão na decisão: 2.21.0.
- A inbox, as tentativas e a DLQ ([0078](0078-consumo-de-eventos-com-inbox-e-dlq.md)) ficam no `service-kit-ts`.
