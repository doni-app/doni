---

status: aceita
date: 2026-12-10
---

# Tokens no formato DTCG, gerados com Style Dictionary 5

## Contexto e problema

Os tokens de design (cores, fontes, espaçamentos, raios, movimento) precisam virar CSS para a web e TypeScript para o app, a partir de uma fonte só.

## Opções consideradas

- DTCG (padrão W3C) + Style Dictionary 5
- Objeto TypeScript
- Tokens Studio + Figma

## Decisão

Escolhida: **DTCG + Style Dictionary 5**, porque é um padrão aberto que gera o `theme.css` e o `tokens.ts` a partir de uma fonte só.

### Consequências

- Bom: mudar uma cor no JSON muda a web e o app juntos.
