---

status: aceita
date: 2026-12-10
---

# Usar quatro linguagens, entrando por etapas

## Contexto e problema

O Doni também é um projeto de aprendizagem. Era preciso decidir quantas linguagens usar nos serviços, sem pôr o piloto em risco.

## Opções consideradas

- As 4 (TS, Go, Rust e Elixir), por etapas
- TS + Go + Rust
- TS + Go
- Só TS

## Decisão

Escolhida: **as 4, por etapas**: TypeScript (NestJS) e Go desde a fundação; Rust (logística) e Elixir (chat) nos seus marcos. É o máximo de aprendizado, com o risco espalhado no tempo.

### Consequências

- Bom: cada linguagem entra quando o seu serviço começa.
- Atenção: Rust e Elixir falam gRPC e validam à mão ([0008](0008-protovalidate-para-validacao.md)). O Rust passou a falar Connect: [0089](0089-connect-rust-no-logistics.md).

## Mais informações

| Linguagem           | Serviços                                                            |
| ------------------- | ------------------------------------------------------------------- |
| TypeScript (NestJS) | identity, organization, campaign, volunteer                         |
| Go                  | beneficiary, inventory, donation, payment, notification, reputation |
| Rust (Axum)         | logistics                                                           |
| Elixir (Phoenix)    | communication                                                       |

As bibliotecas de cada linguagem estão nos [guias das linguagens](../linguagens/).
