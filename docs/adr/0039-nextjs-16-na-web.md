---

status: aceita
date: 2026-12-10
---

# Usar Next.js 16 (App Router) na web

## Contexto e problema

A web reúne o painel das entidades, o admin e as páginas públicas, que precisam aparecer bem no WhatsApp e no Google.

## Opções consideradas

- Next.js 16 (App Router), com saída standalone no nosso Kubernetes
- TanStack Start
- React Router 8
- Vite + Astro

## Decisão

Escolhida: **Next.js 16 (App Router)** para o painel, o admin e as páginas públicas, com saída standalone no nosso Kubernetes.

### Consequências

- Bom: páginas públicas geradas no servidor, com prévia de link (foto e título) no WhatsApp e no Google.
- Bom: mais material e suporte de primeira no shadcn ([0013](0013-shadcn-ui-sobre-base-ui-na-web.md)) e no Storybook.
- Ruim: o modelo de cache e de Server Components é o mais difícil de aprender.
