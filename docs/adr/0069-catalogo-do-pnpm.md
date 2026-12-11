---

status: aceita
date: 2026-12-11
---

# Versões compartilhadas pelo catálogo do pnpm

## Contexto e problema

Vários pacotes usam as mesmas dependências (React, TypeScript, Tailwind, Storybook, Vitest). Se cada um tiver a sua versão, a web e o app divergem.

## Opções consideradas

- Catálogo do pnpm
- Cada pacote com as suas versões

## Decisão

Escolhida: **catálogo do pnpm**. As versões ficam num lugar só (`pnpm-workspace.yaml`), e cada pacote diz só `"react": "catalog:"`.

### Consequências

- Bom: subir uma versão é mudar uma linha.
- Bom: a web usa o mesmo React do Expo (19.3.0).
- Atenção: o React segue a versão que o Expo usa, e não a mais nova.

## Mais informações

- Toda versão nova passa pela regra dos 3 dias (`minimumReleaseAge`, [0003](0003-pnpm-12-e-node-26.md)).
