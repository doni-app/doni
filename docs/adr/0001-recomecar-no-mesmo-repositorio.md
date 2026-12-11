---

status: aceita
date: 2026-12-10
---

# Recomeçar do zero no mesmo repositório

## Contexto e problema

O código que existia (Turborepo, app Expo de exemplo e serviços vazios) não seguia mais a arquitetura planejada. Era preciso decidir onde recomeçar.

## Opções consideradas

- Mesmo repositório `doni-app/doni`, recomeçando do zero
- Repositório novo
- Não mexer no GitHub ainda

## Decisão

Escolhida: **mesmo repositório, recomeçando do zero**, porque mantém as issues, as etiquetas e o endereço, e o código antigo continua no histórico.

### Consequências

- Bom: issues, etiquetas e o link do projeto continuam os mesmos.
- Bom: o código antigo fica guardado na tag [`legado-v0`](https://github.com/doni-app/doni/tree/legado-v0).

## Mais informações

- A limpeza foi feita num commit novo, sem reescrever o histórico.
