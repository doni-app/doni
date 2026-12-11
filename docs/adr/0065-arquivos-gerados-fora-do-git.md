---

status: aceita
date: 2026-12-11
---

# Arquivos gerados pelos tokens ficam fora do git

## Contexto e problema

O Style Dictionary gera `theme.css` e `tokens.js` a partir dos JSON dos tokens. É preciso decidir se esses arquivos vão para o git.

## Opções consideradas

- Não vão para o git: o Nx gera no build, com cache
- Vão para o git

## Decisão

Escolhida: **não vão para o git**. Os JSON em `libs/tokens/tokens/` são a única fonte de verdade.

### Consequências

- Bom: não dá para editar o gerado por engano.
- Bom: o Nx gera de novo só quando um JSON muda (cache).
- Ruim: o diff de um PR mostra a mudança no JSON, e não o CSS resultante.

## Mais informações

- Saída em `libs/tokens/dist/` (no `.gitignore`).
- Quem depende dos tokens (`ui-web`, `ui-native`) roda o build deles antes, pelo `dependsOn: ["^build"]` do Nx.
