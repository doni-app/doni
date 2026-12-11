---

status: aceita
date: 2026-12-10
---

# Usar shadcn/ui sobre Base UI nos componentes da web

## Contexto e problema

O painel, o admin e as páginas públicas precisam de componentes acessíveis (diálogos, menus, formulários) sem começar do zero.

## Opções consideradas

- shadcn/ui sobre Base UI
- React Aria Components
- shadcn sobre Radix
- Componentes próprios

## Decisão

Escolhida: **shadcn/ui sobre Base UI**, porque são componentes prontos, copiados para dentro do projeto.

### Consequências

- Bom: o código dos componentes é nosso e pode ser ajustado ao design.
- Ruim: datas e moeda em PT-BR ficam por nossa conta.
