---

status: aceita
date: 2026-12-11
---

# Health check por HTTP: `/livez` e `/readyz`

## Contexto e problema

O Kubernetes pergunta a cada serviço se ele está vivo e se está pronto para receber pedidos.

## Opções consideradas

- HTTP `GET /livez` e `GET /readyz`
- O protocolo de health do gRPC (`grpc.health.v1.Health`)

## Decisão

Escolhida: **HTTP**, na mesma porta do serviço. `/livez` responde se o processo está de pé. `/readyz` confere o banco e o Kafka.

### Consequências

- Bom: igual nas quatro linguagens, e dá para testar com `curl`.
- Bom: o Kubernetes entende direto (`httpGet`).
- Aceito: o health do gRPC teria suporte desigual (o connect-node não traz pronto).
