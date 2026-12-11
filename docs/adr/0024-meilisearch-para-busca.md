---

status: aceita
date: 2026-12-10
---

# Usar Meilisearch, alimentado por eventos, para a busca

## Contexto e problema

A busca junta dados de vários serviços (pedidos, entidades e campanhas) e precisa tolerar erro de digitação, ignorar acento e filtrar por categoria e distância.

## Opções consideradas

- Meilisearch alimentado por eventos
- Typesense
- Postgres (FTS + pg_trgm + PostGIS)

## Decisão

Escolhida: **Meilisearch alimentado por eventos**: um serviço de busca escuta o Kafka e mantém um índice com pedidos, entidades e campanhas. Licença MIT na versão comunitária.

### Consequências

- Bom: a busca não consulta os bancos dos outros serviços.
