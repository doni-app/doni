---

status: aceita
date: 2026-12-13
---

# Cliente Kafka no Go: franz-go

## Contexto e problema

Os serviços Go só consomem do Kafka: publicar é pela outbox ([0020](0020-outbox-com-debezium.md)). A imagem é a `distroless/static`, que pede um binário estático ([0082](0082-um-dockerfile-com-estagios-dev-e-prod.md)).

## Opções consideradas

- franz-go
- `confluent-kafka-go` (sobre a librdkafka, com CGO)
- `segmentio/kafka-go`

## Decisão

Escolhida: **franz-go**, com o plugin `kotel` para o OpenTelemetry.

### Consequências

- Bom: Go puro e ativo. O binário continua estático.
- Aceito: o `confluent-kafka-go` exige CGO, e o binário deixaria de rodar na `distroless/static`. O `segmentio/kafka-go` tem manutenção lenta.

## Mais informações

- Versões na decisão: franz-go v1.22.4, `kotel` v1.7.1.
- A inbox, as tentativas e a DLQ ([0078](0078-consumo-de-eventos-com-inbox-e-dlq.md)) ficam no `service-kit-go`.
