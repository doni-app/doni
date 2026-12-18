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
| Migrações           | Atlas Community + `drizzle-kit export`          | 1.4.4 / 1.0.0-rc.6      | `drizzle-kit migrate`, Atlas oficial (licença fechada)                  |
| Kafka               | `@platformatic/kafka`                           | 2.21.0                  | `@confluentinc/kafka-javascript`, `kafkajs`                             |
| Logs                | pino + `nestjs-pino`                            | 10.4.0 / 5.3.2          | logger do Nest em JSON                                                  |
| Configuração        | Zod 4                                           | 4.6.7                   | Valibot, à mão                                                          |
| Rastreio e métricas | `sdk-node` + lista explícita de instrumentações | 0.302.0                 | `auto-instrumentations-node`, `instrumentation-fastify` (descontinuada) |
| JWT                 | `jose`                                          | 6.3.1                   | —                                                                       |
| Testes              | Vitest + Testcontainers                         | 5.1.2 / 12.2.2          | —                                                                       |

## O modelo: identity

O `apps/identity` é o serviço para copiar ([0076](../adr/0076-esqueletos-dos-servicos-antes-das-issues.md)): três casos de uso, do RPC à outbox, com teste de integração.

```
apps/identity/
├── src/
│   ├── domain/                 Account (agregado), DisplayName, eventos e erros
│   ├── application/
│   │   ├── ports/              AccountRepository, ProfileReader, Clock
│   │   ├── commands/           register-account/, update-profile/ (com o teste ao lado)
│   │   ├── queries/            get-me/
│   │   └── testing/fakes.ts    portas em memória, fora do build
│   ├── entrypoints/connect/    identity.handler.ts (+ teste de integração)
│   ├── infrastructure/
│   │   ├── postgres/           schema.ts (Drizzle), repositório, leitor, tradutor de eventos
│   │   └── system-clock.ts
│   ├── identity.module.ts      a única peça que conhece o Nest (0057)
│   ├── config.ts               Zod
│   ├── instrumentation.ts      OTel, carregado com --import
│   └── main.ts
├── migrations/                 Atlas (no git)
├── atlas.hcl, drizzle.config.ts
└── Dockerfile
```

- **Camadas:** o Biome barra, em `domain/` e `application/`, imports de Nest, Fastify, Drizzle, `pg`, Connect, contratos gerados e das camadas de fora (`noRestrictedImports` por pasta no `biome.json`, [0046](../adr/0046-arquitetura-hexagonal-com-habitos-da-clean.md)). Do kit, entram só `result`, `ids` e `use-case`.
- **Ids de usuário:** `UserId.from(sub)`, e não um UUIDv7 ([0095](../adr/0095-id-do-usuario-e-o-sub-do-zitadel.md)). O `currentUser(context).id` já é um `UserId`.
- **Idempotência:** o `RegisterAccount` devolve a conta que já existe. Se dois pedidos chegam juntos, o `save` usa `insert … on conflict do nothing` e só quem inseriu grava o evento.
- **Fakes:** os testes dos casos de uso usam portas em memória (`application/testing/fakes.ts`), sem Nest e sem banco.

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

**Dockerfile** ([0082](../adr/0082-um-dockerfile-com-estagios-dev-e-prod.md)), com o contexto na raiz do repositório:

```
docker build -f apps/identity/Dockerfile --target prod -t doni/identity .
```

- `deps`: `node:26.15.0-trixie-slim`, o pnpm 12.28.0 pelo `npm` (o Node 25 tirou o corepack), e o `buf` e o Go copiados das imagens oficiais, para gerar o código dos contratos ([0071](../adr/0071-codigo-gerado-dos-contratos-fora-do-git.md)).
- `dev`: `tsc --watch` e `node --watch`, para o Tilt. Parte da base `doni-ts-dev` (`infra/ts-dev/Dockerfile`), uma só para todos os serviços TS, com as dependências, o kit e os contratos.
- `build` → `prod`: `pnpm deploy --prod` e a `distroless/nodejs26-debian13:nonroot`, fixada pelo digest. A distroless não tem tag por versão do Node; o digest garante a mesma imagem até o Renovate trocar.
- O `.dockerignore` da raiz serve a todos os serviços.

## Banco

**`pg`** (node-postgres), que tem instrumentação oficial do OpenTelemetry, e **Drizzle 1.0** ([0022](../adr/0022-sql-primeiro-e-migracoes-com-atlas.md)). A 1.0 ainda é RC: começar nela evita migrar o código depois, e as migrações são do Atlas, o que diminui o risco. Rever quando a 1.0 estável sair.

**Migrações com o Atlas Community.** O esquema nasce no Drizzle (`src/infrastructure/postgres/schema.ts`, que também reexporta a `outbox` do kit) e vira migração assim:

```
schema.ts ──drizzle-kit export──▶ tmp/schema.sql (fora do git)
                                        │
              atlas migrate diff ───────┴──▶ migrations/<data>_<nome>.sql + atlas.sum (no git)
```

| Comando                                | O que faz                                           |
| -------------------------------------- | --------------------------------------------------- |
| `nx run identity:db:diff --name=add_x` | gera a migração do que mudou no `schema.ts`         |
| `nx run identity:db:lint`              | avisa de mudança destrutiva na última migração      |
| `nx run identity:db:validate`          | confere o `atlas.sum` (ninguém editou uma migração) |

- O Atlas calcula as diferenças num Postgres descartável (`docker://postgres/19.0-alpine`), então precisa do Docker.
- Nunca edite uma migração que já foi para a `develop`: crie outra.
- O `drizzle-kit` pede a permissão `skills` do pnpm (instalar skills de agente que vêm no pacote). Ela está negada em `permissions` no `pnpm-workspace.yaml`: as nossas skills ficam em `.agents/skills`.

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
- O `startTelemetry` não trata sinais. No SIGTERM, o `startService` termina os pedidos em andamento, fecha os recursos do serviço, envia os últimos spans e só então sai, em até 25 s.
- Atenção: o OpenTelemetry JS 3 trocou o `sdk-trace-base` (descontinuado) pelo `sdk-trace`. Exemplos antigos da internet usam o nome velho e o `new SimpleSpanProcessor(exporter)`; agora é `new SimpleSpanProcessor({ exporter })`.

## JWT

**`jose`**, que valida com o JWKS do Zitadel em cache ([0083](../adr/0083-servicos-validam-o-jwt.md)) e não tem dependências. No kit, o `authInterceptor` do Connect põe o usuário no contexto, e o handler o lê com `currentUser(context)`. O `id` é um `UserId` ([0095](../adr/0095-id-do-usuario-e-o-sub-do-zitadel.md)); um token cujo `sub` não é só dígitos recebe `unauthenticated`.

## Testes

**Vitest** ([0035](../adr/0035-vitest-e-jest-para-testes.md)) e **Testcontainers** com o Postgres de verdade (`postgres:19.0-alpine`) ([0036](../adr/0036-playwright-maestro-e-testcontainers.md)). É preciso ter o Docker rodando.

Os testes do `ui-web` e do `ui-native` rodam num Chromium, que cancela as requisições quando a rede do computador muda. O Atlas e o Testcontainers criam e apagam redes do Docker, então esses dois testes rodam sozinhos (`"parallelism": false` no Nx), e no CI vêm antes dos outros. Se um deles falhar com `Failed to fetch dynamically imported module` logo depois dos testes de serviço, espere uns 15 segundos e rode de novo.

- O `testcontainers` traz o `ssh2` e o `cpu-features`, que tentam compilar bindings nativos de SSH. Ficam bloqueados no `allowBuilds`: o Testcontainers fala com o Docker pelo socket local.
- **`@doni/service-kit-ts/testing`**: `startPostgres({ migrations })` sobe o Postgres e aplica os `.sql` de `migrations/` em ordem, sem o binário do Atlas. O teste de integração do identity é o exemplo.
