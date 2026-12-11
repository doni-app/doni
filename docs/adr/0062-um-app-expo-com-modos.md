---

status: aceita
date: 2026-12-11
---

# Um app Expo, com modos

## Contexto e problema

O app atende doadores, colaboradores das entidades e entregadores. Os documentos de planejamento falam em "App mobile · Doador, colaborador, entregador". Nas telas do doador, o perfil tem "Sou colaborador de uma entidade · trocar para o modo entidade", e o app da entidade tem "Voltar ao modo doador · suas doações pessoais ficam separadas".

## Opções consideradas

- Um app, com modos
- Dois apps (doador e entidade)

## Decisão

Escolhida: **um app, com modos**, porque segue o desenho das telas.

### Consequências

- Bom: um login só (Zitadel, [0023](0023-zitadel-para-identidade-e-login.md)) e uma página na loja.
- Bom: metade dos builds do EAS (o plano grátis dá 15 por mês, [0033](0033-eas-para-build-do-app.md)).
- Bom: o modo simples vive dentro do modo entidade.
- Atenção: cada modo precisa ficar bem separado no código e na navegação, para o app não virar um só bloco.

## Mais informações

- O app (`apps/mobile`) é criado no marco M1.
- O app do entregador parceiro ficou para depois do piloto ([#28](https://github.com/doni-app/doni/issues/28)).
