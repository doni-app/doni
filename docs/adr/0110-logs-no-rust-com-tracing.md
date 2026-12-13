---

status: aceita
date: 2026-12-13
---

# Logs e rastros no Rust com `tracing`

## Contexto e problema

Os logs seguem o formato comum ([0081](0081-logs-em-json-sem-dados-pessoais.md)), e os rastros vão para o OpenTelemetry ([0031](0031-opentelemetry-e-grafana-lgtm.md)).

## Opções consideradas

- `tracing`, com saída JSON e `tracing-opentelemetry`
- `log` com `env_logger`

## Decisão

Escolhida: **`tracing`**. O kit Rust ajusta os nomes dos campos ao formato comum (`trace_id`, `span_id`, `service`).

### Consequências

- Bom: é o padrão do ecossistema assíncrono do Rust (Tokio, Axum).

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
- Versões na decisão: `tracing` 0.1.44, `tracing-subscriber` 0.3.23, `tracing-opentelemetry` 0.34.0, `opentelemetry-otlp` 0.33.1.
