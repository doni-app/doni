---

status: aceita
date: 2026-12-10
---

# Usar Valkey para cache

## Contexto e problema

Alguns dados vivem pouco e são lidos muito: limite de tentativas, códigos temporários e posição do entregador.

## Opções consideradas

- Valkey
- Redis 8
- Nenhum por enquanto

## Decisão

Escolhida: **Valkey**, a continuação aberta do Redis (BSD, Linux Foundation), com os mesmos comandos e bibliotecas.

### Consequências

- Bom: funciona com as bibliotecas de Redis.
