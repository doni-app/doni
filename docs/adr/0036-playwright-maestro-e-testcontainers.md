---

status: aceita
date: 2026-12-10
---

# Testes ponta a ponta e de integração: Playwright, Maestro e Testcontainers

## Contexto e problema

O fluxo do piloto precisa ser testado do jeito que a pessoa usa, e os serviços precisam ser testados com Postgres e Kafka de verdade.

## Opções consideradas

- Playwright (web), Maestro (app) e Testcontainers (serviços)
- Detox no lugar do Maestro
- Só Playwright por enquanto

## Decisão

Escolhida: **Playwright para a web, Maestro para o app (Android e iOS) e Testcontainers** para testar serviços com Postgres e Kafka de verdade.

### Consequências

- Bom: os testes do Maestro são YAML curtos e legíveis.
- Bom: o Testcontainers tem biblioteca para as 4 linguagens.
