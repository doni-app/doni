---

status: aceita
date: 2026-12-11
---

# Serviços TS compilados com `tsc` e empacotados com `pnpm deploy`

## Contexto e problema

Os serviços TS precisam virar uma imagem pequena, com stack traces legíveis e com o OpenTelemetry funcionando.

## Opções consideradas

- `tsc` e `pnpm deploy --prod`
- Empacotar num arquivo só (tsdown ou esbuild)
- `nest build` com SWC

## Decisão

Escolhida: **`tsc`** (project references, como nas libs) e **`pnpm deploy --prod`**, que gera uma pasta só com o serviço e as dependências de produção. O serviço roda com `node --import ./instrumentation.js dist/main.js`: no ESM, o OTel precisa carregar antes de tudo.

### Consequências

- Bom: a mesma ferramenta de build do resto do repositório.
- Bom: o OTel reconhece as bibliotecas, porque elas não são empacotadas.
- Ruim: a imagem fica maior que com tudo num arquivo só.
