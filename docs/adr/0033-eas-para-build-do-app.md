---

status: aceita
date: 2026-12-10
---

# Build e distribuição do app com EAS

## Contexto e problema

O app precisa ser compilado para Android e iOS, publicado nas lojas e receber correções rápidas.

## Opções consideradas

- EAS Build + EAS Update (Expo)
- Build no GitHub Actions (`eas build --local` ou fastlane)

## Decisão

Escolhida: **EAS Build + EAS Update**, porque gera iOS sem Mac, envia para TestFlight e Play e manda correções de JavaScript sem nova versão na loja.

### Consequências

- Bom: ninguém da equipe precisa de um Mac.
- Atenção: o plano grátis tem 15 builds Android e 15 iOS por mês e 1.000 usuários ativos no EAS Update. Acima disso, Starter a US$ 19/mês.
