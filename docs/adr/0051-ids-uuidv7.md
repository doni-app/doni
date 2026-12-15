---

status: aceita
date: 2026-12-11
---

# Ids em UUIDv7, com um tipo próprio por agregado

## Contexto e problema

Todo agregado precisa de um id. A escolha afeta o desempenho do banco, a segurança (o id revela algo?) e o modo simples, que funciona sem internet.

## Fatores da decisão

- O app no modo simples funciona offline e reenvia o que ficou pendente. Reenviar não pode duplicar ([0017](0017-comandos-sem-barramento-proprio.md)).
- Ids aparecem em URLs e eventos.

## Opções consideradas

- UUIDv7
- UUIDv4
- Número sequencial

## Decisão

Escolhida: **UUIDv7 em todos os agregados**, com um **tipo próprio por agregado** no código (`DonationId`, `CampaignId`), e não uma `string` solta. Onde uma pessoa lê ou digita o código (por exemplo, `DON-8P3R-22`), ele é um campo à parte, curto e legível.

### Consequências

- Bom: o UUIDv7 é ordenado pelo tempo, o que mantém o índice do banco eficiente. O Postgres 18 gera com `uuidv7()`.
- Bom: o app pode gerar o id na hora, mesmo offline. Reenviar a mesma doação usa o mesmo id e não a duplica.
- Bom: o compilador não deixa passar um id de campanha onde se espera um de doação.
- Bom: o id não revela quantas doações existem.
- Atenção: o UUIDv7 revela o momento em que foi criado. Não serve como segredo.

## Prós e contras das opções

### UUIDv4

- Ruim: aleatório, espalha as inserções pelo índice e deixa o banco mais lento.

### Número sequencial

- Bom: curto.
- Ruim: revela o volume (doação nº 1.532) e não pode ser gerado offline.

## Mais informações

- Exceção: o id do usuário é o `sub` do Zitadel, e não um UUIDv7 ([0095](0095-id-do-usuario-e-o-sub-do-zitadel.md)).
