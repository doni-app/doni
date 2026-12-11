---

status: aceita
date: 2026-12-10
---

# Documentar e testar componentes com Storybook 11

## Contexto e problema

Os componentes da web e do app precisam de um lugar para serem vistos, documentados e testados isoladamente.

## Opções consideradas

- Storybook 11 na web e no React Native, com os addons de acessibilidade e Vitest
- Ladle
- Página própria no Next

## Decisão

Escolhida: **Storybook 11 na web e no React Native**, com os addons de acessibilidade e Vitest, porque testa a acessibilidade e a interação de cada componente no CI.

### Consequências

- Bom: cada componente tem a sua vitrine e os seus testes.
- Atenção: o Storybook do React Native roda dentro de um app Expo.
