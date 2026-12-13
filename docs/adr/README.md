# Registro de decisões (ADRs)

Cada decisão técnica do Doni tem um arquivo aqui: o problema, as opções, a escolha e por quê. O formato é o [MADR](https://adr.github.io/madr/), em português.

Os ADRs 0001 a 0040 correspondem às decisões D01 a D40 do planejamento.

## Fundação

| Nº                                                 | Decisão                                         | Data       |
| -------------------------------------------------- | ----------------------------------------------- | ---------- |
| [0001](0001-recomecar-no-mesmo-repositorio.md)     | Recomeçar do zero no mesmo repositório          | 2026-12-10 |
| [0002](0002-nx-para-o-monorepo.md)                 | Usar Nx para o monorepo                         | 2026-12-10 |
| [0003](0003-pnpm-12-e-node-26.md)                  | Usar pnpm 12 e Node 26 LTS                      | 2026-12-10 |
| [0004](0004-biome-para-lint-e-formatacao.md)       | Usar Biome para lint e formatação do TypeScript | 2026-12-10 |
| [0005](0005-idioma-do-codigo-e-da-documentacao.md) | Código em inglês, documentação e telas em PT-BR | 2026-12-10 |

## Tipos e contratos

| Nº                                            | Decisão                                                               | Data       |
| --------------------------------------------- | --------------------------------------------------------------------- | ---------- |
| [0006](0006-protobuf-e-buf-para-contratos.md) | Usar Protobuf e Buf como fonte dos contratos                          | 2026-12-10 |
| [0007](0007-connectrpc-ate-os-apps.md)        | Usar ConnectRPC até o app e a web                                     | 2026-12-10 |
| [0008](0008-protovalidate-para-validacao.md)  | Validar com protovalidate, no próprio contrato                        | 2026-12-10 |
| [0009](0009-formato-dos-eventos.md)           | Eventos em Protobuf, com envelope CloudEvents e documentação AsyncAPI | 2026-12-10 |

## Design system

| Nº                                                            | Decisão                                                     | Data       |
| ------------------------------------------------------------- | ----------------------------------------------------------- | ---------- |
| [0010](0010-tokens-compartilhados-e-componentes-separados.md) | Tokens compartilhados, componentes separados para app e web | 2026-12-10 |
| [0011](0011-tokens-dtcg-com-style-dictionary.md)              | Tokens no formato DTCG, gerados com Style Dictionary 5      | 2026-12-10 |
| [0012](0012-nativewind-no-app.md)                             | Usar NativeWind v5 com Tailwind 4 no app                    | 2026-12-10 |
| [0013](0013-shadcn-ui-sobre-base-ui-na-web.md)                | Usar shadcn/ui sobre Base UI nos componentes da web         | 2026-12-10 |
| [0014](0014-storybook-para-documentar-componentes.md)         | Documentar e testar componentes com Storybook 11            | 2026-12-10 |

## Serviços e infraestrutura

| Nº                                                         | Decisão                                                                    | Data       |
| ---------------------------------------------------------- | -------------------------------------------------------------------------- | ---------- |
| [0015](0015-quatro-linguagens-por-etapas.md)               | Usar quatro linguagens, entrando por etapas                                | 2026-12-10 |
| [0016](0016-kafka-como-barramento-de-eventos.md)           | Usar Kafka (KRaft) como barramento de eventos                              | 2026-12-10 |
| [0017](0017-comandos-sem-barramento-proprio.md)            | Comandos sem barramento próprio                                            | 2026-12-10 |
| [0018](0018-temporal-no-processo-da-doacao.md)             | Conduzir o processo da doação com Temporal                                 | 2026-12-10 |
| [0019](0019-openfga-para-permissoes.md)                    | Usar OpenFGA para permissões                                               | 2026-12-10 |
| [0020](0020-outbox-com-debezium.md)                        | Publicar eventos pela outbox, com Debezium                                 | 2026-12-10 |
| [0021](0021-postgresql-com-cloudnativepg.md)               | Um cluster PostgreSQL com CloudNativePG, um database por serviço           | 2026-12-10 |
| [0022](0022-sql-primeiro-e-migracoes-com-atlas.md)         | SQL primeiro, com migrações de todos os serviços pelo Atlas                | 2026-12-10 |
| [0023](0023-zitadel-para-identidade-e-login.md)            | Usar Zitadel para identidade e login                                       | 2026-12-10 |
| [0024](0024-meilisearch-para-busca.md)                     | Usar Meilisearch, alimentado por eventos, para a busca                     | 2026-12-10 |
| [0025](0025-valkey-para-cache.md)                          | Usar Valkey para cache                                                     | 2026-12-10 |
| [0026](0026-cloudflare-r2-para-arquivos.md)                | Usar Cloudflare R2 para arquivos e fotos                                   | 2026-12-10 |
| [0027](0027-tilt-e-kind-no-ambiente-local.md)              | Ambiente local com Tilt e kind, por perfis                                 | 2026-12-10 |
| [0028](0028-external-secrets-e-infisical.md)               | Segredos com External Secrets Operator e Infisical                         | 2026-12-10 |
| [0029](0029-oracle-oke-em-sao-paulo.md)                    | Kubernetes de produção na Oracle (OKE), em São Paulo, com nós Arm          | 2026-12-10 |
| [0030](0030-opentofu-para-infraestrutura.md)               | Usar OpenTofu para infraestrutura como código                              | 2026-12-10 |
| [0031](0031-opentelemetry-e-grafana-lgtm.md)               | Observabilidade com OpenTelemetry e Grafana LGTM no cluster                | 2026-12-10 |
| [0032](0032-argo-cd-para-deploy.md)                        | Deploy com Argo CD (GitOps)                                                | 2026-12-10 |
| [0033](0033-eas-para-build-do-app.md)                      | Build e distribuição do app com EAS                                        | 2026-12-10 |
| [0034](0034-nx-cloud-para-cache-no-ci.md)                  | Cache remoto do Nx com Nx Cloud                                            | 2026-12-10 |
| [0035](0035-vitest-e-jest-para-testes.md)                  | Testes de TypeScript com Vitest 5, e Jest só no app                        | 2026-12-10 |
| [0036](0036-playwright-maestro-e-testcontainers.md)        | Testes ponta a ponta e de integração: Playwright, Maestro e Testcontainers | 2026-12-10 |
| [0037](0037-renovate-para-dependencias.md)                 | Atualizar dependências com Renovate                                        | 2026-12-10 |
| [0038](0038-conventional-commits-commitlint-e-lefthook.md) | Conventional Commits com commitlint e Lefthook, e versões com nx release   | 2026-12-10 |
| [0039](0039-nextjs-16-na-web.md)                           | Usar Next.js 16 (App Router) na web                                        | 2026-12-10 |
| [0040](0040-expo-router-no-app.md)                         | Navegação do app com Expo Router                                           | 2026-12-10 |

## Decisões da montagem do repositório

| Nº                                                | Decisão                                                                       | Data       |
| ------------------------------------------------- | ----------------------------------------------------------------------------- | ---------- |
| [0041](0041-licenca-agpl-e-mit.md)                | Licença AGPL-3.0-or-later nos serviços e apps, MIT nos pacotes compartilhados | 2026-12-11 |
| [0042](0042-mise-para-versoes-das-ferramentas.md) | Fixar as versões das ferramentas com mise                                     | 2026-12-11 |
| [0043](0043-pastas-apps-e-libs.md)                | Organizar o monorepo em `apps/` e `libs/`                                     | 2026-12-11 |

## Arquitetura dos serviços

| Nº                                                         | Decisão                                                                           | Data       |
| ---------------------------------------------------------- | --------------------------------------------------------------------------------- | ---------- |
| [0044](0044-glossario-e-mapa-de-contextos.md)              | Manter um glossário e um mapa de contextos                                        | 2026-12-11 |
| [0045](0045-ddd-tatico-onde-ha-regra.md)                   | Usar DDD tático só nos serviços com regras de negócio                             | 2026-12-11 |
| [0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md) | Arquitetura dos serviços: hexagonal, com os hábitos da Clean que padronizam       | 2026-12-11 |
| [0047](0047-cqrs-leve-dentro-do-servico.md)                | CQRS leve: separar comandos e consultas dentro do serviço                         | 2026-12-11 |
| [0048](0048-sem-event-sourcing.md)                         | Sem event sourcing; histórico em tabelas só de inserção                           | 2026-12-11 |
| [0049](0049-eventos-de-dominio-e-de-integracao.md)         | Separar eventos de domínio e de integração; eventos completos, sem dados pessoais | 2026-12-11 |

## Nomes e convenções

| Nº                                                           | Decisão                                                                               | Data       |
| ------------------------------------------------------------ | ------------------------------------------------------------------------------------- | ---------- |
| [0050](0050-organization-como-nome-da-entidade-no-codigo.md) | No código, a entidade se chama `organization`                                         | 2026-12-11 |
| [0051](0051-ids-uuidv7.md)                                   | Ids em UUIDv7, com um tipo próprio por agregado                                       | 2026-12-11 |
| [0052](0052-pastas-dentro-dos-servicos.md)                   | Pastas dentro dos serviços: `domain`, `application`, `entrypoints` e `infrastructure` | 2026-12-11 |
| [0053](0053-convencoes-de-nomes.md)                          | Convenções de nomes no código                                                         | 2026-12-11 |

## Padrões de código

| Nº                                                   | Decisão                                                                              | Data       |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------ | ---------- |
| [0054](0054-factories-no-agregado.md)                | Agregados nascem e voltam do banco por métodos de fábrica                            | 2026-12-11 |
| [0055](0055-repositorio-e-transacao-por-agregado.md) | Um repositório por agregado; o `save` grava o agregado e a outbox na mesma transação | 2026-12-11 |
| [0056](0056-erros-como-valor.md)                     | Erros esperados como valor, em todas as linguagens                                   | 2026-12-11 |
| [0057](0057-injecao-de-dependencia.md)               | Injeção de dependência só na borda; casos de uso são classes comuns                  | 2026-12-11 |
| [0058](0058-sem-barramento-interno-de-comandos.md)   | Sem barramento interno de comandos: o entrypoint chama o caso de uso direto          | 2026-12-11 |
| [0059](0059-facade-so-dentro-de-adapter.md)          | Facade só por dentro de um adapter, sem camada própria                               | 2026-12-11 |
| [0060](0060-servicos-de-dominio.md)                  | Serviço de domínio só para regras que envolvem mais de um agregado                   | 2026-12-11 |
| [0061](0061-kits-compartilhados-dos-servicos.md)     | Kits compartilhados dos serviços: `service-kit-ts` e `service-kit-go`                | 2026-12-11 |

## Design system do M0

| Nº                                                   | Decisão                                                                 | Data       |
| ---------------------------------------------------- | ----------------------------------------------------------------------- | ---------- |
| [0062](0062-um-app-expo-com-modos.md)                | Um app Expo, com modos (doador, entidade)                               | 2026-12-11 |
| [0063](0063-storybook-do-app-no-navegador.md)        | Componentes do app no Storybook pelo navegador agora; no celular depois | 2026-12-11 |
| [0064](0064-tokens-primitivos-semanticos-e-modos.md) | Tokens primitivos e semânticos, com claro, escuro e simples como modos  | 2026-12-11 |
| [0065](0065-arquivos-gerados-fora-do-git.md)         | Arquivos gerados pelos tokens ficam fora do git                         | 2026-12-11 |
| [0066](0066-icones-lucide.md)                        | Ícones do Lucide, com traço 1,8                                         | 2026-12-11 |
| [0067](0067-fontes-dentro-do-projeto.md)             | Fontes servidas pelo próprio projeto                                    | 2026-12-11 |
| [0068](0068-seis-componentes-base.md)                | Seis componentes base, na web e no app                                  | 2026-12-11 |
| [0069](0069-catalogo-do-pnpm.md)                     | Versões compartilhadas pelo catálogo do pnpm                            | 2026-12-11 |

## Contratos (passo 5)

| Nº                                                      | Decisão                                                                                | Data       |
| ------------------------------------------------------- | -------------------------------------------------------------------------------------- | ---------- |
| [0070](0070-contratos-numa-lib-so.md)                   | Contratos numa lib só: `libs/contracts`                                                | 2026-12-11 |
| [0071](0071-codigo-gerado-dos-contratos-fora-do-git.md) | Código gerado dos contratos fica fora do git                                           | 2026-12-11 |
| [0072](0072-plugins-do-buf-locais.md)                   | Plugins do buf rodam localmente                                                        | 2026-12-11 |
| [0073](0073-service-interno-separado.md)                | RPCs internos num service separado: `<Contexto>InternalService`                        | 2026-12-11 |
| [0074](0074-mensagens-de-validacao-em-pt-br.md)         | Mensagens de validação em PT-BR: CEL nas regras de negócio, mapa por ruleId nas padrão | 2026-12-11 |
| [0075](0075-lint-e-breaking-do-buf.md)                  | `buf lint` STANDARD e `buf breaking` WIRE_JSON                                         | 2026-12-11 |

## Serviços: base comum

| Nº                                                       | Decisão                                                                    | Data       |
| -------------------------------------------------------- | -------------------------------------------------------------------------- | ---------- |
| [0076](0076-esqueletos-dos-servicos-antes-das-issues.md) | Esqueletos de todos os serviços antes de distribuir as issues              | 2026-12-11 |
| [0077](0077-nx-para-go-rust-e-elixir.md)                 | Nx com o plugin `@nx-go/nx-go` no Go e targets simples no Rust e no Elixir | 2026-12-11 |
| [0078](0078-consumo-de-eventos-com-inbox-e-dlq.md)       | Consumo de eventos: inbox, três tentativas e DLQ                           | 2026-12-11 |
| [0079](0079-health-check-http.md)                        | Health check por HTTP: `/livez` e `/readyz`                                | 2026-12-11 |
| [0080](0080-configuracao-por-variaveis-de-ambiente.md)   | Configuração só por variáveis de ambiente, conferidas na partida           | 2026-12-11 |
| [0081](0081-logs-em-json-sem-dados-pessoais.md)          | Logs em JSON no stdout, com trace_id e sem dados pessoais                  | 2026-12-11 |
| [0082](0082-um-dockerfile-com-estagios-dev-e-prod.md)    | Um Dockerfile por serviço, com estágios `dev` e `prod`; imagens distroless | 2026-12-11 |
| [0083](0083-servicos-validam-o-jwt.md)                   | Os serviços também validam o JWT                                           | 2026-12-11 |

## Ambiente local

| Nº                                                   | Decisão                                                                          | Data       |
| ---------------------------------------------------- | -------------------------------------------------------------------------------- | ---------- |
| [0084](0084-ambiente-local-com-tasks-do-mise.md)     | Ambiente local com tasks do mise, por perfis, num terminal só                    | 2026-12-11 |
| [0085](0085-dados-locais-dentro-do-kind.md)          | Dados locais ficam dentro do kind; `--reset` recria o cluster                    | 2026-12-11 |
| [0086](0086-seeds-pelos-rpcs.md)                     | Seeds pelos próprios RPCs, idempotentes, com datas a partir do início do comando | 2026-12-11 |
| [0087](0087-zitadel-com-opentofu-e-logins-locais.md) | Zitadel configurado com OpenTofu, com logins padrão só no local                  | 2026-12-11 |

## Serviços em TypeScript

| Nº                                            | Decisão                                                          | Data       |
| --------------------------------------------- | ---------------------------------------------------------------- | ---------- |
| [0088](0088-nestjs-12-sobre-fastify.md)       | NestJS 12 sobre Fastify, com o Connect como plugin               | 2026-12-11 |
| [0089](0089-injecao-sem-metadata-de-tipos.md) | NestJS sem `emitDecoratorMetadata`: toda injeção por token       | 2026-12-11 |
| [0090](0090-build-com-tsc-e-pnpm-deploy.md)   | Serviços TS compilados com `tsc` e empacotados com `pnpm deploy` | 2026-12-11 |
| [0091](0091-pg-e-drizzle-1-0.md)              | Banco no TS: driver `pg` e Drizzle 1.0                           | 2026-12-11 |
| [0092](0092-cliente-kafka-platformatic.md)    | Cliente Kafka no TS: `@platformatic/kafka`                       | 2026-12-11 |
| [0093](0093-logs-com-pino.md)                 | Logs no TS com pino                                              | 2026-12-11 |
| [0094](0094-config-com-zod.md)                | Conferência da configuração no TS com Zod                        | 2026-12-11 |

## Serviços em Go

| Nº                                         | Decisão                                                                   | Data       |
| ------------------------------------------ | ------------------------------------------------------------------------- | ---------- |
| [0095](0095-servidor-http-com-net-http.md) | Serviços Go com `net/http` da biblioteca padrão                           | 2026-12-13 |
| [0096](0096-pgx-e-sqlc.md)                 | Banco no Go: pgx direto, com sqlc                                         | 2026-12-13 |
| [0097](0097-golangci-lint-e-gofumpt.md)    | Lint e formatação do Go: golangci-lint com uma lista escolhida, e gofumpt | 2026-12-13 |
| [0098](0098-testes-go-com-testify.md)      | Testes Go com `testing` e testify, e fakes escritos à mão                 | 2026-12-13 |
| [0099](0099-cliente-kafka-franz-go.md)     | Cliente Kafka no Go: franz-go                                             | 2026-12-13 |
| [0100](0100-logs-com-slog.md)              | Logs no Go com `log/slog`                                                 | 2026-12-13 |
| [0101](0101-config-go-com-caarlos0-env.md) | Conferência da configuração no Go com `caarlos0/env`                      | 2026-12-13 |
| [0102](0102-jwt-go-com-jwx.md)             | Validação do JWT no Go com `lestrrat-go/jwx`                              | 2026-12-13 |

## Serviços em Rust (código no M4)

| Nº                                                     | Decisão                                                                     | Data       |
| ------------------------------------------------------ | --------------------------------------------------------------------------- | ---------- |
| [0103](0103-rust-no-mise-e-workspace-cargo-na-raiz.md) | Rust no mise da raiz, com um workspace Cargo na raiz                        | 2026-12-13 |
| [0104](0104-connect-rust-no-logistics.md)              | O logistics fala Connect, com connect-rust                                  | 2026-12-13 |
| [0105](0105-codigo-rust-gerado-pelo-buf.md)            | Código Rust gerado pelo `buf generate`, com plugins locais                  | 2026-12-13 |
| [0106](0106-crates-por-camada-no-rust.md)              | No Rust, um crate por camada                                                | 2026-12-13 |
| [0107](0107-erros-no-rust-com-thiserror.md)            | Erros no Rust: `thiserror` no domínio e na aplicação, `anyhow` só no `main` | 2026-12-13 |
| [0108](0108-pasta-sqlx-no-git.md)                      | A pasta `.sqlx/` do SQLx vai para o git                                     | 2026-12-13 |
| [0109](0109-cliente-kafka-rdkafka.md)                  | Cliente Kafka no Rust: `rdkafka`                                            | 2026-12-13 |
| [0110](0110-logs-no-rust-com-tracing.md)               | Logs e rastros no Rust com `tracing`                                        | 2026-12-13 |
| [0111](0111-config-no-rust-com-config.md)              | Configuração no Rust com o crate `config`                                   | 2026-12-13 |
| [0112](0112-jwt-no-rust-com-jsonwebtoken.md)           | Validação do JWT no Rust com `jsonwebtoken` e um cache de chaves no kit     | 2026-12-13 |
| [0113](0113-lint-e-testes-no-rust.md)                  | Lint e testes no Rust: rustfmt, clippy, fakes à mão e Testcontainers        | 2026-12-13 |

## Em aberto

Temas ainda sem decisão. Cada um vira um ADR quando for decidido.

- **Canal da comunidade:** GitHub Discussions agora, Discord depois?
- **Produto:** critérios de verificação das entidades; MFA obrigatório para colaboradores das entidades?
- **Depois do piloto:** malha de serviços (Linkerd, mTLS), teste de contrato com Pact, assinatura de imagens com cosign e SBOM.
- **Depois do piloto:** movimentos da cidade ([#27](https://github.com/doni-app/doni/issues/27)) e app do entregador parceiro ([#28](https://github.com/doni-app/doni/issues/28)).

## Como registrar uma decisão nova

1. Copie o [`template.md`](template.md) para `NNNN-titulo-curto.md`, com o próximo número.
2. Escreva com `status: proposta` e abra um PR para discutir.
3. Ao aprovar, mude para `status: aceita` e acrescente a linha neste índice.
4. Um ADR aceito não é reescrito. Se a decisão mudar, crie um novo e marque o antigo como `substituída por [NNNN](…)`.
