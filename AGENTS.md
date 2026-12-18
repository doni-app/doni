# Doni: instruções para agentes

Plataforma de doações de código aberto para Marcelândia e Sinop (MT). Monorepo Nx com serviços em TypeScript e Go, contratos em Protobuf e eventos no Kafka. Responda e documente em **PT-BR**; código, commits e contratos em **inglês** (ADR 0005).

Este arquivo é só o mapa. O detalhe está nos guias e nas skills: leia o que a tarefa pedir, não tudo.

## Onde está cada coisa

| Caminho                           | O que é                                                                                                 |
| --------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `apps/<serviço>/`                 | um serviço por contexto, cada um com o próprio banco                                                    |
| `libs/contracts/`                 | os `.proto` (RPCs e eventos) e o AsyncAPI                                                               |
| `libs/service-kit-{ts,go}/`       | peças comuns dos serviços: erros, ids, auth, outbox, consumidor, testes                                 |
| `libs/{tokens,ui-web,ui-native}/` | design system                                                                                           |
| `infra/`, `Tiltfile`              | ambiente local (kind + Tilt)                                                                            |
| `docs/arquitetura/`               | [glossário](docs/arquitetura/glossario.md) e [mapa de contextos](docs/arquitetura/mapa-de-contextos.md) |
| `docs/adr/README.md`              | índice das decisões                                                                                     |
| `docs/linguagens/`                | bibliotecas e jeito de escrever em cada linguagem                                                       |

Serviços para copiar: `apps/identity` (TS) e `apps/notification` (Go).

## Comandos

Uma vez: `mise install` e `pnpm install`. O mise fixa as versões; se uma ferramenta não estiver no PATH, use `mise exec -- <comando>`.

```bash
pnpm exec nx affected -t lint typecheck test build    # só o que mudou desde o develop
pnpm exec nx run-many -t test -p identity             # um projeto
pnpm exec biome check --write .                       # formata e confere TS, JSON e CSS
pnpm exec nx show project <nome>                      # alvos de um projeto
```

- Os testes de serviço usam Testcontainers: precisam do Docker ligado.
- `pnpm exec nx` em vez de `npx` ou de um `nx` global.
- Depois de mudar um `.proto`: `pnpm exec nx run contracts:generate`.

## Regras que o código não mostra

- **Código gerado não vai para o git** (contratos, ADR 0071; consultas do sqlc, ADR 0065). Não edite: mude a fonte e gere de novo.
- **Dependências entre camadas:** `domain/` e `application/` não importam framework, banco nem contrato gerado (ADR 0046). O Biome e o depguard barram; não desligue a regra.
- **Um serviço nunca lê o banco de outro.** Conversa por RPC ou evento.
- **Evento sai pela outbox**, na mesma transação da mudança (ADR 0020). Não publique direto no Kafka.
- **Nada de dado pessoal em evento ou log** (ADRs 0049 e 0081).
- **Id de usuário é o `sub` do Zitadel**, não um UUID (ADR 0095). Os outros ids são UUIDv7.
- **Migração já publicada não se edita.** Crie outra (skill `add-migration`).
- **Dependência nova:** só versão publicada há 3 dias ou mais, fixada. No TS, pelo `catalog:` do `pnpm-workspace.yaml`. Uma biblioteca nova muda o guia da linguagem.
- **Texto que o usuário lê** é em PT-BR, inclusive mensagem de validação (ADR 0074).

## Skills

Ficam em `.agents/skills/<nome>/SKILL.md`. Se a tarefa for uma destas, leia a skill antes de começar:

| Tarefa                                             | Skill                                  |
| -------------------------------------------------- | -------------------------------------- |
| funcionalidade ou regra nova num serviço           | `add-use-case-ts` ou `add-use-case-go` |
| operação ou campo novo num contrato                | `add-rpc`                              |
| tabela, coluna ou índice                           | `add-migration`                        |
| reagir a um evento de outro serviço                | `add-event-consumer`                   |
| serviço novo                                       | `add-service`                          |
| subir o ambiente, pegar um token, seguir um evento | `run-local-env`                        |
| registrar uma decisão técnica                      | `write-adr`                            |

Para chamar a API sem navegador, `mise run token <email>` imprime o token de uma conta local.

## Como trabalhar

- Faça só o que foi pedido. Decisão de arquitetura, biblioteca nova ou mudança de contrato: mostre as opções e pergunte antes.
- Regra de negócio nova vem com teste. Correção de bug vem com um teste que falhava antes.
- Antes de dizer que terminou, rode `lint`, `typecheck`, `test` e `build` dos projetos afetados e diga o que rodou e o resultado.
- Commits: Conventional Commits em inglês, com o projeto Nx como escopo (`feat(identity): add avatar`). O PR entra no `develop`, com um assunto só.
- **Peça confirmação antes de:** `git push`, abrir PR, apagar dados (`mise run dev --reset`) ou mexer em qualquer cluster que não seja o `kind-doni`.
- Não leia nem escreva segredo (`.env`, chaves). As senhas do ambiente local não são segredo.
- Quem abre o PR responde pelo código. Diga no PR que usou IA ([CONTRIBUTING.md](CONTRIBUTING.md#uso-de-ia)).
