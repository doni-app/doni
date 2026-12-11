---

status: aceita
date: 2026-12-11
---

# Tokens primitivos e semânticos, com claro, escuro e simples como modos

## Contexto e problema

O design system tem um tema claro, um tema escuro (o "modo rua", nas telas do entregador) e o modo simples, para quem tem pouca familiaridade com tecnologia. É preciso decidir como organizar os tokens ([0011](0011-tokens-dtcg-com-style-dictionary.md)) para que os componentes não mudem de um modo para o outro.

## Opções consideradas

- Primitivos + semânticos, com claro, escuro e simples como modos
- Uma lista plana de tokens

## Decisão

Escolhida: **primitivos + semânticos, com modos**.

```
primitivo:  palette.petroleo.620 = #0e4c55
semântico:  color.pet = {palette.petroleo.620}   (claro)
            color.pet = {palette.ipe.190}        (escuro: a ação vira ipê)
simples:    spacing.control = 64 px (em vez de 52) · texto com 17 px ou mais
```

Os componentes usam só os semânticos. Trocar de modo é trocar uma classe (`.dark`, `.simple`), e os modos podem se somar.

### Consequências

- Bom: o componente não tem `if` de modo.
- Bom: um teste confere o contraste de 4,5:1 em todas as cores de texto, nos dois temas.
- Atenção: a paleta bruta não sai no CSS, de propósito. Quem precisar de uma cor nova cria um token semântico.

## Mais informações

- Arquivos: `libs/tokens/tokens/{primitive,semantic,modes}/*.json`, no formato DTCG 2025.10.
- O número da paleta é a escuridão da cor: 10 × (100 − luminosidade OKLCH em %).
- O modo simples também troca os tamanhos de texto dos componentes (botão, rótulo, selo, erro) para 17 px, e os alvos de toque para 56 px.
- O teste de contraste achou a cor Pix sobre o fundo Pix com 4,28:1. A cor `pix` foi escurecida de #0E7C72 para #0E766D (4,63:1).
