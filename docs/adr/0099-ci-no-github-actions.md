---

status: aceita
date: 2026-12-18
---

# CI no GitHub Actions, só do que mudou

## Contexto e problema

O repositório é público e recebe PR de gente de fora. Cada mudança precisa ser conferida sem depender de alguém lembrar de rodar os testes, sem gastar dinheiro e sem dar acesso a quem abre um PR.

## Opções consideradas

- GitHub Actions com `nx affected`, e um job final que resume os outros
- GitHub Actions com um workflow por serviço
- CI em outro lugar (CircleCI, Buildkite)

## Decisão

Escolhida: **GitHub Actions com `nx affected`**. É grátis no repositório público, inclusive o runner Arm, e o Nx já sabe o que cada mudança afeta.

```mermaid
flowchart LR
  PR[PR ou push no develop] --> A[Código<br/>lint, tipos, testes,<br/>build, contratos, migrações]
  A -->|serviços que mudaram| B[Imagem de cada serviço<br/>runner Arm]
  A --> C[CI<br/>resume os outros]
  B --> C
  PR --> T[Título do PR]
```

| Assunto               | Como fica                                                                                                        |
| --------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Verificações exigidas | `CI` e `Título do PR`. A lista de serviços muda; esses dois nomes, não                                           |
| O que é conferido     | só os projetos afetados, comparados com o último CI verde do `develop`                                           |
| Contratos             | `buf breaking` contra o `develop`: mudança que quebra quem já usa é barrada                                      |
| Imagens               | montadas no Arm, como na produção ([0029](0029-oracle-oke-em-sao-paulo.md)); ainda não são publicadas            |
| Merge                 | só squash, e o título do PR vira o commit. O commitlint confere o título                                         |
| Proteção do `develop` | PR, verificações verdes e uma aprovação. Só o mantenedor principal pode passar por cima                          |
| Branch padrão         | `develop` até a primeira versão                                                                                  |
| Permissão do workflow | só leitura. As Actions são fixadas pelo hash, e o Renovate atualiza ([0037](0037-renovate-para-dependencias.md)) |
| Cache                 | Nx Cloud: só o `develop` grava, e o PR apenas lê ([0034](0034-nx-cloud-para-cache-no-ci.md))                     |

### Consequências

- Bom: um PR que só muda um texto não monta imagem nem roda a suíte inteira.
- Bom: o evento é `pull_request`, e não `pull_request_target`: o código de um fork roda sem segredo.
- Atenção: mudar o `pnpm-lock.yaml` ou o `nx.json` afeta muitos projetos, e o CI demora mais.
- Atenção: o teste de uma ponta à outra no cluster não roda no CI. Ele continua no ambiente local ([0084](0084-ambiente-local-com-tasks-do-mise.md)).

## Mais informações

- A publicação das imagens entra com o deploy na nuvem.
- O workflow está em `.github/workflows/`.
