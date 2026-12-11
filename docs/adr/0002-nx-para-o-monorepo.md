---

status: aceita
date: 2026-12-10
---

# Usar Nx para o monorepo

## Contexto e problema

O repositório junta apps e serviços em quatro linguagens (ver [0015](0015-quatro-linguagens-por-etapas.md)). Rodar build e testes de tudo a cada mudança fica lento, no CI e na máquina de cada dev.

## Opções consideradas

- Nx
- Turborepo
- moon
- Sem ferramenta

## Decisão

Escolhida: **Nx**, porque monta um grafo de projetos de várias linguagens e roda só o que mudou (`affected`), com cache.

### Consequências

- Bom: o CI e os devs rodam só o que foi afetado por uma mudança.
- Bom: o resultado de tarefas repetidas vem do cache (o cache remoto está em [0034](0034-nx-cloud-para-cache-no-ci.md)).

## Mais informações

- Pastas do monorepo: [0043](0043-pastas-apps-e-libs.md).
