---

status: aceita
date: 2026-12-13
---

# Configuração no Rust com o crate `config`

## Contexto e problema

A configuração vem de variáveis de ambiente e é conferida na partida ([0080](0080-configuracao-por-variaveis-de-ambiente.md)).

## Opções consideradas

- `config`, só com a fonte de ambiente
- `figment`
- `envy`

## Decisão

Escolhida: **`config`**, só com a fonte de ambiente, lendo para uma struct com serde. Se faltar um campo, o erro diz qual.

### Consequências

- Bom: ativo e muito usado.
- Aceito: o `figment` está sem versão desde 2024, e o `envy` foi abandonado em 2021.

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
- Versão na decisão: 0.15.27.
