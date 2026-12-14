# TypeScript (NestJS)

Serviços: identity, organization, campaign e volunteer. Kit: `libs/service-kit-ts` ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)).

Este guia lista as bibliotecas e ferramentas dos serviços em TypeScript. As decisões de arquitetura, que valem para todas as linguagens, estão nos [ADRs](../adr/README.md).

**Para trocar uma biblioteca**, abra um PR que muda este arquivo e diga o porquê. O histórico do git é o registro. Se a troca atravessar serviços, for difícil de desfazer ou abrir exceção a um ADR, ela vira ADR ([critério](../adr/README.md#quando-escrever-um-adr)).

A coluna "Versão" é a da decisão. Depois que o código existe, vale o que está no catálogo do pnpm (`pnpm-workspace.yaml`).

## Resumo

| Para quê            | Escolha                                         | Versão                  | Descartadas                                                             |
| ------------------- | ----------------------------------------------- | ----------------------- | ----------------------------------------------------------------------- |
| Servidor HTTP       | NestJS sobre Fastify + `connect-fastify`        | 12.6.3 / 5.12.8 / 2.4.1 | Express 5                                                               |
| Injeção             | por token, sem `emitDecoratorMetadata`          | —                       | metadata de tipos                                                       |
| Build               | `tsc` + `pnpm deploy --prod`                    | —                       | tsdown/esbuild, `nest build` com SWC                                    |
| Banco               | `pg` + Drizzle 1.0                              | 8.23.1 / 1.0.0-rc.6     | postgres.js, Drizzle 0.45                                               |
| Kafka               | `@platformatic/kafka`                           | 2.21.0                  | `@confluentinc/kafka-javascript`, `kafkajs`                             |
| Logs                | pino + `nestjs-pino`                            | 10.4.0 / 5.3.2          | logger do Nest em JSON                                                  |
| Configuração        | Zod 4                                           | 4.6.7                   | Valibot, à mão                                                          |
| Rastreio e métricas | `sdk-node` + lista explícita de instrumentações | 0.302.0                 | `auto-instrumentations-node`, `instrumentation-fastify` (descontinuada) |
| JWT                 | `jose`                                          | 6.3.1                   | —                                                                       |
| Testes              | Vitest + Testcontainers                         | 5.1.2 / 12.2.2          | —                                                                       |

## Servidor HTTP

NestJS ([0015](../adr/0015-quatro-linguagens-por-etapas.md)) sobre **Fastify**, com o ConnectRPC entrando como plugin do Fastify. É mais rápido que o Express, tem plugin oficial do Connect, e o Nest 12 já é ESM, como o resto do repositório.

```ts
const app = await NestFactory.create(IdentityModule, new FastifyAdapter());
await app
	.getHttpAdapter()
	.getInstance()
	.register(fastifyConnectPlugin, {
		routes: (router) =>
			router.service(IdentityService, app.get(IdentityHandler)),
	});
```

## Injeção sem metadata de tipos

O jeito clássico do Nest descobre o que injetar pelo tipo dos parâmetros do construtor, o que exige `emitDecoratorMetadata`. O compilador do Vitest não suporta essa opção. Aqui, **toda injeção é explícita, por token**, montada no módulo com `useFactory` ([0057](../adr/0057-injecao-de-dependencia.md)).

```ts
{ provide: UpdateProfile,
  useFactory: (repo, clock) => instrumented(new UpdateProfile(repo, clock)),
  inject: [PROFILE_REPOSITORY, CLOCK] }
```

- Atenção: exemplos da internet que contam com a metadata não funcionam copiados direto.

## Build

**`tsc`** (project references, como nas libs) e **`pnpm deploy --prod`**, que gera uma pasta só com o serviço e as dependências de produção. O serviço roda com `node --import ./instrumentation.js dist/main.js`: no ESM, o OpenTelemetry precisa carregar antes de tudo. Sem empacotar num arquivo só, o OTel reconhece as bibliotecas, e os stack traces ficam legíveis. A imagem fica um pouco maior.

## Banco

**`pg`** (node-postgres), que tem instrumentação oficial do OpenTelemetry, e **Drizzle 1.0** ([0022](../adr/0022-sql-primeiro-e-migracoes-com-atlas.md)). A 1.0 ainda é RC: começar nela evita migrar o código depois, e as migrações são do Atlas, o que diminui o risco. Rever quando a 1.0 estável sair.

## Kafka

Os serviços só consomem: publicar é pela outbox ([0020](../adr/0020-outbox-com-debezium.md)). **`@platformatic/kafka`** é TypeScript puro e ativo, sem compilação nativa, e roda na distroless sem ajuste. O `kafkajs` está abandonado desde fevereiro de 2023. A inbox, as tentativas e a DLQ ([0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md)) ficam no kit, e entram nele junto com o primeiro serviço TS que consumir eventos (no M0, só o notification, em Go, consome).

## Logs

**pino com `nestjs-pino`**. A instrumentação do OTel acrescenta `trace_id` e `span_id`, no formato comum ([0081](../adr/0081-logs-em-json-sem-dados-pessoais.md)), sem código próprio.

## Configuração

**Zod 4**, só para conferir as variáveis de ambiente na partida ([0080](../adr/0080-configuracao-por-variaveis-de-ambiente.md)). Os contratos continuam com protovalidate.

```ts
export const config = z
	.object({
		PORT: z.coerce.number().default(8080),
		DATABASE_URL: z.url(),
		KAFKA_BROKERS: z.string(),
	})
	.parse(process.env);
```

## Rastreio e métricas

**`@opentelemetry/sdk-node`** com uma lista explícita, só do que usamos: `http`, `undici`, `pg`, `pino` e **`@fastify/otel`**. O antigo `instrumentation-fastify` foi descontinuado, e o próprio time do Fastify indica o `@fastify/otel`. O `auto-instrumentations-node` ligaria umas 40 bibliotecas e deixaria a partida mais lenta.

O kit faz tudo num `startTelemetry({ service })`, chamado pelo `src/instrumentation.ts` do serviço:

```ts
import { startTelemetry } from "@doni/service-kit-ts/otel";
startTelemetry({ service: "identity" });
```

- O destino vem dos `OTEL_*` oficiais ([0080](../adr/0080-configuracao-por-variaveis-de-ambiente.md)). Os exportadores OTLP já vêm com o `sdk-node`.
- No ESM, o hook de carregamento é o **síncrono** do `import-in-the-middle` (`module.registerHooks`). O `module.register()` antigo está descontinuado no Node 26 (DEP0205).
- O pino só ganha `trace_id` e `span_id`. O log continua saindo pelo stdout ([0081](../adr/0081-logs-em-json-sem-dados-pessoais.md)).
- `/livez` e `/readyz` não geram span.
- Atenção: o OpenTelemetry JS 3 trocou o `sdk-trace-base` (descontinuado) pelo `sdk-trace`. Exemplos antigos da internet usam o nome velho e o `new SimpleSpanProcessor(exporter)`; agora é `new SimpleSpanProcessor({ exporter })`.

## JWT

**`jose`**, que valida com o JWKS do Zitadel em cache ([0083](../adr/0083-servicos-validam-o-jwt.md)) e não tem dependências. No kit, o `authInterceptor` do Connect põe o usuário no contexto, e o handler o lê com `currentUser(context)`.

## Testes

**Vitest** ([0035](../adr/0035-vitest-e-jest-para-testes.md)) e **Testcontainers** com o Postgres de verdade (`postgres:18.7-alpine`) ([0036](../adr/0036-playwright-maestro-e-testcontainers.md)). É preciso ter o Docker rodando.

- O `testcontainers` traz o `ssh2` e o `cpu-features`, que tentam compilar bindings nativos de SSH. Ficam bloqueados no `allowBuilds`: o Testcontainers fala com o Docker pelo socket local.
