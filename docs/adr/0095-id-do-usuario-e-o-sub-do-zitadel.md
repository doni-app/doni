---

status: aceita
date: 2026-12-15
---

# O id do usuário é o `sub` do Zitadel, e não um UUIDv7

## Contexto e problema

O [0051](0051-ids-uuidv7.md) diz que todo agregado tem id em UUIDv7. O usuário nasce no Zitadel ([0023](0023-zitadel-para-identidade-e-login.md)), e o `sub` do token é um número em texto, como `"345377791925026818"`. Todo serviço recebe esse `sub` no JWT ([0083](0083-servicos-validam-o-jwt.md)). Era preciso decidir qual id representa a pessoa nos contratos, nos eventos e nos bancos.

## Opções consideradas

- O `sub` do Zitadel em todo lugar
- Um UUIDv7 próprio no identity, com uma coluna `zitadel_subject`

## Decisão

Escolhida: **o `sub` do Zitadel em todo lugar**. Nenhum serviço precisa traduzir o token para descobrir quem é a pessoa.

- **Contratos:** os campos `user_id` são texto só com dígitos, com até 64 caracteres (`pattern: "^[0-9]+$"`, `max_len: 64`).
- **Kits:** um tipo próprio, `UserId` no TS e `id.UserID` no Go. O `auth` dos kits recusa um token cujo `sub` não tenha esse formato.
- **Outbox:** a coluna `aggregate_id` passa a ser `text`, porque a chave dos eventos do identity é o `user_id`.
- **Bancos:** colunas de usuário são `text`.

```
app ──JWT(sub=3453…)──▶ donation: donor_id = sub, direto
identity ──UserRegistered{user_id:"3453…"}──▶ notification, reputation…
```

### Consequências

- Bom: um serviço que precisa saber quem chamou não faz nenhuma consulta a mais.
- Bom: o identity não guarda um mapa de ids, e o token não precisa de uma claim extra.
- Ruim: trocar de provedor de login mudaria os ids, a não ser que o novo provedor importe os usuários com os mesmos ids.
- Atenção: o `sub` não é dado pessoal, mas também não é segredo. Ele pode ir em eventos e logs ([0049](0049-eventos-de-dominio-e-de-integracao.md), [0081](0081-logs-em-json-sem-dados-pessoais.md)).

### Como confirmar

- O contrato e o `auth` dos kits recusam um `user_id` que não seja só dígitos (testes em `libs/contracts`, `libs/service-kit-ts` e `libs/service-kit-go`).

## Prós e contras das opções

### UUIDv7 próprio no identity

- Bom: os ids ficam independentes do Zitadel.
- Ruim: os outros serviços precisariam traduzir o `sub`, com uma claim extra no token (Actions do Zitadel chamando o identity) ou com uma consulta ao identity a cada pedido. É uma peça a mais já no M0.
