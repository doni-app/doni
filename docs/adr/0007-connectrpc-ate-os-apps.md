---

status: aceita
date: 2026-12-10
---

# Usar ConnectRPC até o app e a web

## Contexto e problema

Os contratos entre serviços já são Protobuf ([0006](0006-protobuf-e-buf-para-contratos.md)). Faltava decidir se o app e a web usam esses mesmos contratos ou ganham uma camada própria.

## Opções consideradas

- ConnectRPC até o app e a web, com endpoint de tela onde for preciso
- GraphQL federado + codegen
- BFF com tRPC

## Decisão

Escolhida: **ConnectRPC até o app e a web**. Telas que juntam muitos dados ganham um método próprio (endpoint de tela). Os mesmos tipos vão do serviço ao app, sem uma segunda fonte.

### Consequências

- Bom: um tipo muda no `.proto` e o app vê o erro de compilação na hora.
- Bom: um GraphQL pode entrar depois como camada, sem mudar os serviços.
- Saiu do planejamento o GraphQL federado (Cosmo Router).
