# syntax=docker/dockerfile:1
# Imagem do organization (ADR 0082). O contexto é a raiz do repositório:
#
#   docker build -f apps/organization/Dockerfile --target prod -t doni/organization .
#
# Estágios: dev (Tilt, sobre a base doni-ts-dev), deps → build → prod (CI) e
# migrate (o Job das migrações, ADR 0022).

# A base do estágio dev. É um argumento para o Tilt não ligar o `migrate` a ela.
ARG TS_DEV=doni-ts-dev

# ---- deps: Node, pnpm e as dependências do organization e das libs dele ----
FROM node:26.15.0-trixie-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818 AS deps
# Certificados para o buf e o Go baixarem dependências por HTTPS.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/*
# O Node 25 tirou o corepack; o pnpm vem do npm, na versão do mise.toml.
RUN npm install -g pnpm@12.28.0
# O código gerado dos contratos fica fora do git (ADR 0071): buf e Go geram aqui,
# nas versões do mise.toml.
COPY --from=bufbuild/buf:1.76.0 /usr/local/bin/buf /usr/local/bin/buf
COPY --from=golang:1.27.5-trixie /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}" GOTOOLCHAIN=local
WORKDIR /repo
# Só os manifestos primeiro: a camada das dependências só muda quando eles mudam.
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY libs/contracts/package.json libs/contracts/
COPY libs/service-kit-ts/package.json libs/service-kit-ts/
COPY apps/organization/package.json apps/organization/
RUN --mount=type=cache,id=pnpm-store,target=/root/.local/share/pnpm/store \
	pnpm install --frozen-lockfile --filter "@doni/organization..."
COPY . .
RUN --mount=type=cache,id=go-mod,target=/root/go/pkg/mod \
	--mount=type=cache,id=buf,target=/root/.cache/buf \
	pnpm --filter @doni/contracts run generate

# ---- dev: o Tilt sincroniza o código e o tsc e o node recarregam ----
# A base (infra/ts-dev/Dockerfile) é uma só para todos os serviços TS, montada
# pelo Tilt: traz as dependências, o kit e os contratos.
FROM ${TS_DEV} AS dev
ENV NODE_ENV=development
COPY apps/organization apps/organization
RUN pnpm exec tsc --build apps/organization/tsconfig.lib.json
CMD ["sh", "-c", "pnpm exec tsc --build apps/organization/tsconfig.lib.json --watch --preserveWatchOutput & exec node --watch --import ./apps/organization/dist/instrumentation.js apps/organization/dist/main.js"]

# ---- build: compila e separa só o que roda em produção ----
FROM deps AS build
RUN pnpm exec tsc --build apps/organization/tsconfig.lib.json
RUN pnpm --filter @doni/organization deploy --prod /out

# ---- migrate: as migrações, aplicadas por um Job antes do serviço (ADR 0022) ----
FROM arigaio/atlas:1.4.4-community@sha256:38526859039f286199373562f14183b8b017c0319b6fad1ae5476aff349cff0d AS migrate
COPY apps/organization/migrations /migrations

# ---- prod: distroless, sem shell e sem root ----
FROM gcr.io/distroless/nodejs26-debian13:nonroot@sha256:98f3e55809fbef854a14bbcfc7a83e70906ff818643b60ff1c997a1c9ff49ac9 AS prod
ENV NODE_ENV=production
WORKDIR /app
COPY --from=build /out ./
EXPOSE 8080
# A imagem já começa com `node`.
CMD ["--import", "./dist/instrumentation.js", "dist/main.js"]
