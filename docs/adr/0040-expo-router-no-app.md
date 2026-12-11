---

status: aceita
date: 2026-12-10
---

# Navegação do app com Expo Router

## Contexto e problema

O app precisa de navegação entre telas, e links e notificações devem abrir a tela certa.

## Opções consideradas

- Expo Router
- React Navigation direto

## Decisão

Escolhida: **Expo Router**: cada arquivo vira uma tela, com rotas tipadas.

### Consequências

- Bom: links e notificações abrem a tela certa sem configuração extra.
- Bom: o mesmo endereço funciona no site e no app.
