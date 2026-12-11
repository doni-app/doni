---

status: aceita
date: 2026-12-11
---

# Seis componentes base, na web e no app

## Contexto e problema

O design system tem 12 famílias de componentes: botões, seleção, campos, status, cards, lista, retorno, recibo, barra inferior, folha inferior e outras. É preciso decidir quais entram já, antes das telas.

## Opções consideradas

- Uma base de 6, na web e no app, com stories e testes
- Todas as 12 famílias agora
- Só o `Button`, para provar que a esteira funciona

## Decisão

Escolhida: **uma base de 6**: `Button`, `Text` e `Heading`, `Icon`, `Badge`, `TextField` e `Card`. O resto entra junto com as telas, em cada marco.

### Consequências

- Bom: a esteira inteira (tokens, Tailwind, NativeWind, Storybook, testes de acessibilidade) fica provada nos dois lados.
- Bom: os componentes seguem as regras do design system: petróleo é a ação da tela, ipê é doar, alvo de toque mínimo de 44 px, status com ícone e texto.
- Atenção: as APIs da web e do app são parecidas, mas não iguais ([0010](0010-tokens-compartilhados-e-componentes-separados.md)). Na web, o `Button` recebe o ícone como filho; no app, pela prop `icon`.

## Mais informações

- Web: `libs/ui-web`, sobre Base UI no padrão do shadcn/ui ([0013](0013-shadcn-ui-sobre-base-ui-na-web.md)). O `TextField` usa o `Field` do Base UI, que liga rótulo, ajuda e erro ao campo.
- App: `libs/ui-native`, com os componentes do `react-native-css` ([0012](0012-nativewind-no-app.md)). Como no celular a cor não passa do pai para o filho, o `Card` avisa os textos de dentro por contexto (`SurfaceContext`).
- Uma violação de acessibilidade reprova o teste (`a11y.test: "error"`).
