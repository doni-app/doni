---

status: aceita
date: 2026-12-14
---

# Chat e presença entre pods com um cluster Erlang (`libcluster`)

## Contexto e problema

O chat usa **Phoenix Channels** (WebSocket, passando pelo Envoy), e o app usa o cliente `phoenix` do npm. Quem está online fica no **Phoenix Presence**. Com mais de um pod, uma mensagem que chega ao pod 1 precisa chegar a quem está conectado no pod 2.

```
 app A ──WS──▶ pod 1 ─┐
                      ├─ PubSub ─ entrega para todos
 app B ──WS──▶ pod 2 ─┘
```

## Opções consideradas

- Cluster Erlang com `libcluster` e o `Phoenix.PubSub` nativo
- PubSub pelo Valkey (`phoenix_pubsub_redis`), sem cluster Erlang

## Decisão

Escolhida: **cluster Erlang**. Os pods se acham pelo DNS do Kubernetes (`libcluster`, estratégia de DNS), e o PubSub e o Presence usam a distribuição nativa da BEAM.

### Consequências

- Bom: o jeito clássico do Elixir, e o que mais ensina sobre a plataforma.
- Bom: o chat não depende do Valkey ([0025](0025-valkey-para-cache.md)).
- Atenção: exige um _Service headless_ no Kubernetes e um segredo compartilhado (o _cookie_ do Erlang), entregue pelo External Secrets ([0028](0028-external-secrets-e-infisical.md)).
- Atenção: as portas da distribuição do Erlang ficam abertas só entre os pods do communication (NetworkPolicy).

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M7, quando o código do communication começar.
- Versões na decisão: `phoenix` 1.8.17, `phoenix_pubsub` 2.4.1, `libcluster` 3.6.1, `bandit` 1.15.0.
