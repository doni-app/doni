---

status: aceita
date: 2026-12-10
---

# Usar Zitadel para identidade e login

## Contexto e problema

O app e o painel precisam de um login só, seguro, com passkeys, e cada entidade tem a sua equipe.

## Opções consideradas

- Zitadel
- Keycloak
- Better Auth dentro do identity-service
- Ory (Kratos + Hydra)

## Decisão

Escolhida: **Zitadel**: OIDC, passkeys e organizações (cada entidade pode ser uma), com tela de login pronta e personalizável. Usa o mesmo cluster Postgres ([0021](0021-postgresql-com-cloudnativepg.md)).

### Consequências

- Bom: um login só para app e painel, com a segurança dos tokens num projeto especializado.
- Licença AGPL desde a v3, sem problema para um projeto aberto ([0041](0041-licenca-agpl-e-mit.md)).
