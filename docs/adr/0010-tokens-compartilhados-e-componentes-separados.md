---

status: aceita
date: 2026-12-10
---

# Tokens compartilhados, componentes separados para app e web

## Contexto e problema

O app (React Native) e a web (Next.js) devem ter a mesma identidade visual. Era preciso decidir o quanto do design system é compartilhado entre os dois.

## Opções consideradas

- Tokens compartilhados, componentes separados para o app e para a web
- Componentes universais com react-native-web
- Só tokens por enquanto

## Decisão

Escolhida: **tokens compartilhados, componentes separados**, porque é mais simples e não leva react-native-web para o Next. O painel web não fica preso a padrões de celular.

### Consequências

- Bom: cores, fontes e espaçamentos vêm de uma fonte só ([0011](0011-tokens-dtcg-com-style-dictionary.md)).
