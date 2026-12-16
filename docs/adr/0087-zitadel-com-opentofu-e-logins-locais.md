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

## Mais informações

- **Edição (2026-12-16), passo 6.6:**
  - O módulo fica em `infra/zitadel/tofu/module`; a raiz do ambiente local, em `infra/zitadel/tofu/local`, roda pelo Tilt.
  - O estado do OpenTofu local fica num Secret dentro do kind e some com o `--reset`, junto com o Zitadel ([0085](0085-dados-locais-dentro-do-kind.md)).
  - A trava das contas locais: o plano falha se o domínio do Zitadel não terminar em `.localhost`.
  - O OpenTofu escreve o ConfigMap `auth` (`AUTH_ISSUER`, `AUTH_AUDIENCE` = id do projeto) que os serviços leem, e o `zitadel-apps` com os ids dos clientes da web e do app.
  - O access token sai em JWT, para os serviços conferirem sem chamar o Zitadel.
  - Um usuário de máquina `seed`, com o papel de cliente de login, entra como as contas locais sem navegador, para o seed ([0086](0086-seeds-pelos-rpcs.md)).
  - O vínculo das contas de entidade e os papéis além de `admin` vêm no M1, com o organization e o OpenFGA.
