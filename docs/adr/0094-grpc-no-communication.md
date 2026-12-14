---

status: aceita
date: 2026-12-14
---

# gRPC no communication, com uma porta própria se for preciso

## Contexto e problema

O communication atende o `CommunicationInternalService` ([0073](0073-service-interno-separado.md)) e chama outros serviços. O Elixir continua em gRPC ([0015](0015-quatro-linguagens-por-etapas.md)); os serviços em Go e em Rust também atendem gRPC ([guia do Go](../linguagens/go.md#servidor-http), [0089](0089-connect-rust-no-logistics.md)).

## Opções consideradas

- Servidor e cliente com o pacote `grpc`, código gerado pelo `protoc-gen-elixir` ([0072](0072-plugins-do-buf-locais.md))

## Decisão

Escolhida: **`grpc` com `protobuf`**, para o servidor e para o cliente.

### Consequências

- Bom: os mesmos contratos de todos os serviços.
- Atenção: o servidor gRPC do Elixir costuma abrir a **própria porta**. Se no M7 não der para dividir a porta com o Phoenix, o communication vira **exceção ao [0080](0080-configuracao-por-variaveis-de-ambiente.md)**: 8080 para HTTP, WebSocket e health; 9090 para gRPC.
- Atenção: a validação continua à mão, com os mesmos ruleIds ([0074](0074-mensagens-de-validacao-em-pt-br.md)).

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M7, quando o código do communication começar.
- Versões na decisão: `grpc` 1.1.0, `protobuf` 0.17.1.
