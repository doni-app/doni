---

status: aceita
date: 2026-12-11
---

# Contratos numa lib só: `libs/contracts`

## Contexto e problema

Os contratos são Protobuf com Buf ([0006](0006-protobuf-e-buf-para-contratos.md)). Faltava decidir onde ficam os `.proto`, onde fica o código gerado para cada linguagem e o que entra no primeiro contrato.

## Opções consideradas

- Uma lib só, `libs/contracts`, com os protos, o pacote TS e o módulo Go
- Pasta `contracts/` na raiz só com os protos, mais `libs/contracts-ts` e `libs/contracts-go`
- Cada serviço gera o próprio código a partir dos protos

## Decisão

Escolhida: **uma lib só, `libs/contracts`** (projeto Nx `contracts`).

```
libs/contracts/
├── buf.yaml  buf.gen.ts.yaml  buf.gen.go.yaml  buf.lock
├── proto/doni/<contexto>/v1/*.proto
├── gen/ts/  gen/go/          gerados, fora do git (0071)
├── src/<contexto>/v1/        o que cada contexto exporta
├── src/validation/           ruleId → mensagem em PT-BR (0074)
├── asyncapi.yaml             tópicos e eventos (0009)
├── package.json              @doni/contracts: "@doni/contracts/identity/v1", "@doni/contracts/validation"
└── go.mod                    módulo Go dos contratos
go.work (raiz)                junta os módulos Go do repositório
```

### Consequências

- Bom: um dono só, e quem procura um contrato acha tudo num lugar.
- Bom: segue `apps/` e `libs/` ([0043](0043-pastas-apps-e-libs.md)).
- Bom: não há cópias divergentes do mesmo código gerado.

## Mais informações

- O `buf` e o Go entram no `mise.toml` ([0042](0042-mise-para-versoes-das-ferramentas.md)): buf 1.76.0 e Go 1.27.5.
- Primeiro contrato: `doni.identity.v1`, com `IdentityService` (`GetMe`, `UpdateProfile`) e os eventos `UserRegistered` e `ProfileUpdated`, só com ids ([0049](0049-eventos-de-dominio-e-de-integracao.md)).
- O AsyncAPI começa já no M0, mínimo: o tópico `doni.identity.v1`, a chave, os headers do CloudEvents e o nome de cada mensagem no proto. O conteúdo dos eventos fica só no `.proto`, para não haver duas cópias. O target `validate-asyncapi` confere o arquivo com o `@asyncapi/parser`; o `@asyncapi/cli` ficou de fora porque traz centenas de pacotes e o postinstall dele escreve no `~/.zshrc` de quem instala.
- O `validate.proto` do protovalidate fica fixado no mesmo commit que o runtime Go (`buf.build/go/protovalidate`) usa, para o TS e o Go entenderem as mesmas regras.
- Rust e Elixir ganham a geração deles nos seus marcos (M4 e M7).
