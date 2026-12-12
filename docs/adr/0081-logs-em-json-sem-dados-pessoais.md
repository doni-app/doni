---

status: aceita
date: 2026-12-11
---

# Logs em JSON no stdout, com trace_id e sem dados pessoais

## Contexto e problema

Os logs das quatro linguagens vão para o Grafana ([0031](0031-opentelemetry-e-grafana-lgtm.md)) e precisam ser lidos e cruzados com os rastros.

## Opções consideradas

- JSON numa linha no stdout, lido pelo coletor do OTel
- Enviar os logs direto pelo SDK do OTel (OTLP)

## Decisão

Escolhida: **JSON numa linha, no stdout**, com campos fixos em todas as linguagens:

```json
{
	"time": "2026-12-11T14:02:11Z",
	"level": "info",
	"service": "identity",
	"trace_id": "4bf9…",
	"span_id": "00f0…",
	"msg": "profile updated",
	"user_id": "0193…"
}
```

**Nunca há dado pessoal no log** (nome, telefone, e-mail, CPF, endereço). Só ids, como nos eventos ([0049](0049-eventos-de-dominio-e-de-integracao.md)).

### Consequências

- Bom: se o coletor cair, o log continua no `kubectl logs`.
- Bom: o `trace_id` leva do log ao rastro no Grafana.

### Como confirmar

- Revisão de PR: nenhum campo com dado pessoal em chamadas de log.
