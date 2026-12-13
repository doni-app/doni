---

status: aceita
date: 2026-12-13
---

# Lint e formatação do Go: golangci-lint com uma lista escolhida, e gofumpt

## Contexto e problema

O código Go precisa de formatação única e de um lint que pegue erros reais sem gerar ruído. A regra de dependência já usa o `depguard` ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)).

## Opções consideradas

- Uma lista escolhida de linters
- Só os linters padrão
- Todos ligados, desligando o que incomodar

## Decisão

Escolhida: **golangci-lint com uma lista escolhida** e o **gofumpt** como formatador.

| Linter                                                      | Pega                                                        |
| ----------------------------------------------------------- | ----------------------------------------------------------- |
| `errcheck`, `govet`, `staticcheck`, `unused`, `ineffassign` | o padrão                                                    |
| `depguard`                                                  | import proibido entre camadas                               |
| `errorlint`                                                 | erro comparado sem `errors.Is` ou `errors.As`               |
| `exhaustive`                                                | `switch` num status do domínio que não cobre todos os casos |
| `gosec`                                                     | falhas de segurança comuns                                  |
| `bodyclose`, `nilerr`                                       | esquecimentos clássicos                                     |

### Consequências

- Bom: cada linter da lista pega um erro real.
- Aceito: os linters mais polêmicos (`wrapcheck`, `varnamelen`) ficam de fora.

## Mais informações

- Versões na decisão: golangci-lint v2.16.0, gofumpt v0.12.0.
