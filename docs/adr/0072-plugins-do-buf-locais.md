---

status: aceita
date: 2026-12-11
---

# Plugins do buf rodam localmente

## Contexto e problema

O `buf` lê os `.proto` e entrega o resultado a um plugin por linguagem, que escreve o código. O plugin pode rodar no computador de quem gera ou nos servidores da Buf (BSR, plugins remotos).

## Opções consideradas

- Locais, com as versões travadas no repositório
- Remotos, no BSR

## Decisão

Escolhida: **locais**.

| Linguagem   | Plugin                                                                                              | De onde vem                                                              |
| ----------- | --------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| TS          | `protoc-gen-es`                                                                                     | `node_modules`, pelo catálogo do pnpm ([0069](0069-catalogo-do-pnpm.md)) |
| Go          | `protoc-gen-go`, `protoc-gen-connect-go`                                                            | diretiva `tool` no `go.mod`, rodando com `go tool`                       |
| Rust (M4)   | `protoc-gen-buffa`, `protoc-gen-connect-rust` ([guia do Rust](../linguagens/rust.md#código-gerado)) | `cargo`, fixado no mise                                                  |
| Elixir (M7) | `protoc-gen-elixir` (com `plugins=grpc`)                                                            | pacote hex `protobuf`                                                    |

### Consequências

- Bom: gera sem internet e sem limite de uso do BSR.
- Bom: o `protoc-gen-es` e o `@bufbuild/protobuf` sobem juntos, porque estão no mesmo catálogo. O código gerado sempre combina com a biblioteca.
- Bom: no TS, a regra dos 3 dias vale sozinha.
- Atenção: a única ida ao BSR é baixar o `validate.proto` do protovalidate. Ele fica travado no `buf.lock`.
