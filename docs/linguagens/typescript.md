# TypeScript (NestJS)

Serviços: identity, organization, campaign e volunteer. Kit: `libs/service-kit-ts` ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)).

Este guia lista as bibliotecas e ferramentas dos serviços em TypeScript. As decisões de arquitetura, que valem para todas as linguagens, estão nos [ADRs](../adr/README.md).

**Para trocar uma biblioteca**, abra um PR que muda este arquivo e diga o porquê. O histórico do git é o registro. Se a troca atravessar serviços, for difícil de desfazer ou abrir exceção a um ADR, ela vira ADR ([critério](../adr/README.md#quando-escrever-um-adr)).

A coluna "Versão" é a da decisão. Depois que o código existe, vale o que está no catálogo do pnpm (`pnpm-workspace.yaml`).

## Resumo

| Para quê      | Escolha                                  | Versão                  | Descartadas                                 |
| ------------- | ---------------------------------------- | ----------------------- | ------------------------------------------- |
| Servidor HTTP | NestJS sobre Fastify + `connect-fastify` | 12.6.3 / 5.12.8 / 2.3.2 | Express 5                                   |
| Injeção       | por token, sem `emitDecoratorMetadata`   | —                       | metadata de tipos                           |
| Build         | `tsc` + `pnpm deploy --prod`             | —                       | tsdown/esbuild, `nest build` com SWC        |
| Banco         | `pg` + Drizzle 1.0                       | 8.23.1 / 1.0.0-rc.6     | postgres.js, Drizzle 0.45                   |
| Kafka         | `@platformatic/kafka`                    | 2.21.0                  | `@confluentinc/kafka-javascript`, `kafkajs` |
| Logs          | pino + `nestjs-pino`                     | 10.4.0 / 5.3.2          | logger do Nest em JSON                      |
| Configuração  | Zod 4                                    | 4.6.7                   | Valibot, à mão                              |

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

Os serviços só consomem: publicar é pela outbox ([0020](../adr/0020-outbox-com-debezium.md)). **`@platformatic/kafka`** é TypeScript puro e ativo, sem compilação nativa, e roda na distroless sem ajuste. O `kafkajs` está abandonado desde fevereiro de 2023. A inbox, as tentativas e a DLQ ([0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md)) ficam no kit.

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
