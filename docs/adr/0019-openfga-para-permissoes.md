---

status: aceita
date: 2026-12-10
---

# Usar OpenFGA para permissões

## Contexto e problema

As permissões do Doni nascem de relações: a Marina é voluntária do CEFAC; a família é atendida pelo CEFAC. Os 12 serviços precisam responder "pode?" e listar "o que pode ver" do mesmo jeito.

## Opções consideradas

- OpenFGA
- Cerbos
- Regras no código + RLS do Postgres

## Decisão

Escolhida: **OpenFGA**, porque um lugar só responde "pode?" e lista "o que pode ver" para os 12 serviços. É projeto da CNCF, com SDK em TS e Go.

### Consequências

- Bom: as regras de acesso ficam num modelo só.
- Ruim: é preciso manter as relações sincronizadas com os serviços.
