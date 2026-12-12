---

status: aceita
date: 2026-12-11
---

# Zitadel configurado com OpenTofu, com logins padrão só no local

## Contexto e problema

O Zitadel ([0023](0023-zitadel-para-identidade-e-login.md)) precisa subir configurado (organização, projeto, apps OIDC da web e do app), e o ambiente local precisa de contas prontas para entrar.

## Opções consideradas

- OpenTofu, com o provider do Zitadel ([0030](0030-opentofu-para-infraestrutura.md))
- Um script que chama a API do Zitadel

## Decisão

Escolhida: **OpenTofu**. O mesmo módulo configura a produção (só o projeto e os apps) e o ambiente local (também as contas).

Contas do ambiente local:

| Login                  | Senha       | Papel                                             |
| ---------------------- | ----------- | ------------------------------------------------- |
| `admin@doni.local`     | `Doni@1234` | admin da plataforma                               |
| `doador@doni.local`    | `Doni@1234` | doador                                            |
| `entidade@doni.local`  | `Doni@1234` | colaborador da "Associação Exemplo" (Marcelândia) |
| `entidade2@doni.local` | `Doni@1234` | colaborador de uma entidade de Sinop              |

### Consequências

- Bom: a configuração do Zitadel local e a de produção vêm do mesmo código.
- Regra: as contas só são criadas contra o cluster `kind-doni`. Contra qualquer outro, o comando recusa e explica.
