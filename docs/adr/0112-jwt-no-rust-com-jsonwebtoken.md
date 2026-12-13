---

status: aceita
date: 2026-12-13
---

# Validação do JWT no Rust com `jsonwebtoken` e um cache de chaves no kit

## Contexto e problema

Os serviços também validam o JWT ([0083](0083-servicos-validam-o-jwt.md)), com as chaves do Zitadel em cache e atualizadas quando o Zitadel as troca.

## Opções consideradas

- `jsonwebtoken`, com um cache de chaves escrito no kit
- `jwtk`, que já traz o cache
- `jwt-authorizer`, próprio para o Axum

## Decisão

Escolhida: **`jsonwebtoken`**, com um cache das chaves (JWKS) no kit Rust, atualizado de tempos em tempos.

### Consequências

- Bom: a biblioteca de JWT mais usada no Rust.
- Ruim: o cache é código nosso, umas 50 linhas, com teste.
- Aceito: o `jwtk` tem poucos usuários, e o `jwt-authorizer` está parado desde 2024.

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
- Versão na decisão: 12.0.0.
