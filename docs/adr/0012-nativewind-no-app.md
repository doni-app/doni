---

status: aceita
date: 2026-12-10
---

# Usar NativeWind v5 com Tailwind 4 no app

## Contexto e problema

O app precisa de uma forma de aplicar estilos que use os mesmos tokens e, se possível, as mesmas classes da web.

## Opções consideradas

- NativeWind v5 (release candidate), com Tailwind 4 igual à web
- NativeWind v4
- Unistyles
- StyleSheet + tokens
- Tamagui

## Decisão

Escolhida: **NativeWind v5 com Tailwind 4**, porque dá um tema só para o app e a web.

### Consequências

- Bom: as mesmas classes (`bg-pet`, `text-tx`) nos dois lados.
- Risco aceito: por ser release candidate, pode ter bugs e mudanças até a versão final.
