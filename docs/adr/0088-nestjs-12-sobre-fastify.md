---

status: aceita
date: 2026-12-11
---

# NestJS 12 sobre Fastify, com o Connect como plugin

## Contexto e problema

Os serviços TS usam NestJS ([0015](0015-quatro-linguagens-por-etapas.md)) e ConnectRPC ([0007](0007-connectrpc-ate-os-apps.md)). O Nest roda sobre Express ou Fastify, e o Connect entra como plugin desse servidor HTTP.

## Opções consideradas

- Fastify, com `@connectrpc/connect-fastify`
- Express 5, com `@connectrpc/connect-express`

## Decisão

Escolhida: **Fastify**.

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

### Consequências

- Bom: mais rápido, com plugin oficial do Connect.
- Bom: o Nest 12 já é ESM, como o resto do repositório.

## Mais informações

- Versões na decisão: `@nestjs/*` 12.6.3, `fastify` 5.12.8, `@connectrpc/connect-fastify` 2.3.2.
