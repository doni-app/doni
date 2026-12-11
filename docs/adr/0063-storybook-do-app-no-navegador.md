---

status: aceita
date: 2026-12-11
---

# Componentes do app no Storybook pelo navegador agora; no celular depois

## Contexto e problema

Os componentes do app (`@doni/ui-native`) precisam de um lugar para serem vistos e testados, como os da web ([0014](0014-storybook-para-documentar-componentes.md)). O app ainda não existe.

## Opções consideradas

- No navegador agora, pelo Storybook com react-native-web; no celular depois
- Só no celular
- Os dois já agora

## Decisão

Escolhida: **no navegador agora, pelo Storybook com react-native-web; no celular depois**. Os componentes do app aparecem no mesmo tipo de Storybook da web, e os testes de acessibilidade e de interação rodam no CI sem celular.

### Consequências

- Bom: não é preciso criar o app para ter os componentes.
- Bom: os mesmos addons da web (acessibilidade e testes com Vitest).
- Risco aceito: o navegador não é o celular. Diferenças do React Native (fontes, sombras, toque) só aparecem quando o Storybook entrar no app.

## Mais informações

- O Storybook no celular (`@storybook/react-native`) entra dentro do `apps/mobile`, no marco M1.
- Framework usado: `@storybook/react-native-web-vite`.
- No navegador, o NativeWind 5 pede as utilities do Tailwind **fora de `@layer`** (`@import "tailwindcss/utilities.css";`). O react-native-web põe estilos próprios fora de camadas, e CSS fora de camada sempre ganha de CSS em camada. Sem isso, as classes chegam ao HTML, mas não valem.
- O Storybook roda pelos scripts do `package.json`, sem o plugin `@nx/storybook`: a versão 24 do plugin só aceita Storybook abaixo do 11.
