---

status: aceita
date: 2026-12-10
---

# Código em inglês, documentação e telas em PT-BR

## Contexto e problema

O Doni é feito para Marcelândia e Sinop, por e para uma comunidade que fala português, mas as bibliotecas e ferramentas usam inglês.

## Opções consideradas

- Código, commits e contratos em inglês; README, ADRs e telas em PT-BR
- Tudo em PT-BR
- Tudo em inglês

## Decisão

Escolhida: **código, commits e contratos em inglês; README, ADRs e telas em PT-BR**, porque combina com as APIs das bibliotecas e deixa a documentação acessível para a comunidade local.

### Consequências

- Bom: o código lê de forma natural ao lado das bibliotecas (`donation.accept()`).
- Bom: quem só lê português entende as decisões e o uso do projeto.
- Atenção: um mesmo conceito tem dois nomes (Doação e `Donation`). O glossário do projeto liga os dois.
