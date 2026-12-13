---

status: aceita
date: 2026-12-13
---

# Cliente Kafka no Rust: `rdkafka`

## Contexto e problema

O logistics consome eventos com o modelo do [0078](0078-consumo-de-eventos-com-inbox-e-dlq.md), que depende de grupos de consumidores.

## Opções consideradas

- `rdkafka` (librdkafka)
- `rskafka` (Rust puro)

## Decisão

Escolhida: **`rdkafka`**.

### Consequências

- Bom: o mesmo motor da maioria dos clientes Kafka, com grupos de consumidores.
- Ruim: compila C no estágio de build do Docker. Roda na distroless `cc` ([0082](0082-um-dockerfile-com-estagios-dev-e-prod.md)).
- Aceito: o `rskafka` não tem grupos de consumidores, e a última versão é de março de 2025.

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
- Versão na decisão: 0.40.0.
