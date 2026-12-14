# Rust (Axum)

Serviço: logistics (código no M4). Kit Rust no M4 ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)).

A estrutura do Rust está nos ADRs: workspace Cargo e mise na raiz ([0088](../adr/0088-rust-no-mise-e-workspace-cargo-na-raiz.md)), Connect com connect-rust ([0089](../adr/0089-connect-rust-no-logistics.md)), um crate por camada ([0090](../adr/0090-crates-por-camada-no-rust.md)) e a pasta `.sqlx/` no git ([0091](../adr/0091-pasta-sqlx-no-git.md)).

Este guia lista as bibliotecas e ferramentas dos serviços em Rust. As decisões de arquitetura, que valem para todas as linguagens, estão nos [ADRs](../adr/README.md).

**Para trocar uma biblioteca**, abra um PR que muda este arquivo e diga o porquê. O histórico do git é o registro. Se a troca atravessar serviços, for difícil de desfazer ou abrir exceção a um ADR, ela vira ADR ([critério](../adr/README.md#quando-escrever-um-adr)).

A coluna "Versão" é a da decisão. Depois que o código existe, vale o que está no `Cargo.toml` da raiz (`[workspace.dependencies]`).

Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.

## Resumo

| Para quê       | Escolha                                                                 | Versão           | Descartadas              |
| -------------- | ----------------------------------------------------------------------- | ---------------- | ------------------------ |
| Código gerado  | `buf generate` com `protoc-gen-buffa` e `protoc-gen-connect-rust`       | —                | `build.rs`               |
| Erros          | `thiserror` no domínio e na aplicação, `anyhow` só no `main`            | 2.0.21 / 1.0.105 | `anyhow` em tudo         |
| Kafka          | `rdkafka`                                                               | 0.40.0           | `rskafka`                |
| Logs e rastros | `tracing` + `tracing-opentelemetry`                                     | 0.1.44 / 0.34.0  | `log` + `env_logger`     |
| Configuração   | `config`, só com a fonte de ambiente                                    | 0.15.27          | `figment`, `envy`        |
| JWT            | `jsonwebtoken` + cache de chaves no kit                                 | 12.0.0           | `jwtk`, `jwt-authorizer` |
| Lint e formato | `rustfmt` + `clippy` (sem `unwrap`, `expect`, `panic!` fora dos testes) | —                | grupo `pedantic`         |
| Testes         | `#[test]`, `#[tokio::test]`, fakes à mão, Testcontainers                | —                | `mockall`                |

## Código gerado

**`buf generate`**, como no TS e no Go: um `generate` do Nx gera tudo. Os plugins `protoc-gen-buffa` e `protoc-gen-connect-rust` ficam fixados no mise (`cargo:`) e são compilados na primeira instalação, o que leva alguns minutos. O código vai para `libs/contracts/gen/rust`, fora do git ([0071](../adr/0071-codigo-gerado-dos-contratos-fora-do-git.md)).

## Erros

Erros esperados são valores ([0056](../adr/0056-erros-como-valor.md)). **`thiserror`** com erros tipados por caso de uso (`CollectionError::WindowClosed`) nos crates de domínio e de aplicação, e **`anyhow` só no `main`**. A assinatura mostra quais erros podem acontecer, e o compilador obriga a tratá-los.

## Kafka

**`rdkafka`** (librdkafka), o mesmo motor da maioria dos clientes Kafka, com grupos de consumidores, que o modelo do [0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md) exige. Compila C no estágio de build do Docker e roda na distroless `cc`. O `rskafka` não tem grupos de consumidores.

## Logs e rastros

**`tracing`**, o padrão do ecossistema assíncrono do Rust (Tokio, Axum). O kit ajusta os nomes dos campos ao formato comum (`trace_id`, `span_id`, `service`) ([0081](../adr/0081-logs-em-json-sem-dados-pessoais.md)).

Também: `tracing-subscriber` 0.3.23 e `opentelemetry-otlp` 0.33.1.

## Configuração

**`config`**, só com a fonte de ambiente, lendo para uma struct com serde. Se faltar um campo, o erro diz qual ([0080](../adr/0080-configuracao-por-variaveis-de-ambiente.md)). O `figment` está sem versão desde 2024, e o `envy` foi abandonado em 2021.

## JWT

**`jsonwebtoken`**, a biblioteca de JWT mais usada no Rust, com um cache das chaves (JWKS) escrito no kit, umas 50 linhas com teste ([0083](../adr/0083-servicos-validam-o-jwt.md)). O `jwtk` tem poucos usuários, e o `jwt-authorizer` está parado desde 2024.

## Lint e testes

**`rustfmt` e `clippy`**: o padrão, mais `unwrap_used`, `expect_used` e `panic` proibidos fora dos testes, em `[workspace.lints]`. O lint cobra o modelo de erros, e não estilo. Testes com `#[test]` e `#[tokio::test]`, **fakes escritos à mão** (como no Go) e Testcontainers na integração.
