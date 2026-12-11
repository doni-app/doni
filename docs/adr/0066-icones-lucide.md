---

status: aceita
date: 2026-12-11
---

# Ícones do Lucide, com traço 1,8

## Contexto e problema

O design system pede ícones com "traço 1,8 · grade 24 · cantos arredondados · herdam a cor do texto", na web e no app.

## Opções consideradas

- Lucide, com traço 1,8
- Tabler
- Phosphor

## Decisão

Escolhida: **Lucide, com traço 1,8**, porque é exatamente esse estilo, é o padrão do shadcn/ui e tem pacote para web (`lucide-react`) e para React Native (`lucide-react-native`). Licença ISC.

### Consequências

- Bom: o componente `Icon` já vem com o traço 1,8 e esconde o ícone do leitor de tela quando ele é só enfeite.
- Atenção: no app, o ícone não herda a cor do texto. A cor vai em `className` (`text-pet`).
- O Phosphor ficou de fora porque os pesos são fixos, sem traço 1,8.
