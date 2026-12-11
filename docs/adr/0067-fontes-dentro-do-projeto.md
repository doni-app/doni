---

status: aceita
date: 2026-12-11
---

# Fontes servidas pelo próprio projeto

## Contexto e problema

O design system usa Bricolage Grotesque (títulos e números grandes), Figtree (texto) e IBM Plex Mono (valores e códigos). É preciso decidir de onde as fontes vêm.

## Opções consideradas

- Arquivos das fontes dentro do projeto: Fontsource na web e `@expo-google-fonts` no app
- Google Fonts pelo link deles

## Decisão

Escolhida: **arquivos dentro do projeto**. Nada é baixado do Google na hora: o IP de quem visita não vai para terceiros (LGPD), e o app funciona sem internet (modo simples).

### Consequências

- Bom: privacidade e funcionamento offline.
- Ruim: um pouco mais de configuração, e as fontes entram no tamanho do app.

## Mais informações

- Web: `@fontsource-variable/bricolage-grotesque`, `@fontsource-variable/figtree` e `@fontsource/ibm-plex-mono` (pesos 500 e 600). O app web importa `@doni/ui-web/fonts`.
- App: `@expo-google-fonts`, quando o `apps/mobile` for criado (M1). No celular, o nome da família muda por peso, então os tokens de fonte ganham valores próprios para o app nesse marco.
