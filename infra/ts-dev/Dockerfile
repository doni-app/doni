# syntax=docker/dockerfile:1
# Base do estágio `dev` dos serviços TypeScript (ADR 0082): Node, pnpm, as
# dependências de todos os serviços, o kit e os contratos já compilados. Uma
# cópia só; cada serviço acrescenta o próprio código. Quem monta é o Tilt
# (infra/services/Tiltfile). O contexto é a raiz do repositório.
#
# A produção não usa esta imagem. As versões são as mesmas do estágio `deps`
# dos Dockerfiles em apps/<serviço>/.
FROM node:26.15.0-trixie-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/*
RUN npm install -g pnpm@12.28.0
COPY --from=bufbuild/buf:1.76.0 /usr/local/bin/buf /usr/local/bin/buf
COPY --from=golang:1.27.5-trixie /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}" GOTOOLCHAIN=local
WORKDIR /repo
# Só os manifestos primeiro: a camada das dependências só muda quando eles mudam.
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY --parents libs/contracts/package.json libs/service-kit-ts/package.json apps/*/package.json ./
RUN --mount=type=cache,id=pnpm-store,target=/root/.local/share/pnpm/store \
	pnpm install --frozen-lockfile --filter "{./apps/*}..."
COPY tsconfig.base.json tsconfig.json ./
COPY libs/contracts libs/contracts
RUN --mount=type=cache,id=go-mod,target=/root/go/pkg/mod \
	--mount=type=cache,id=buf,target=/root/.cache/buf \
	pnpm --filter @doni/contracts run generate
COPY libs/service-kit-ts libs/service-kit-ts
RUN pnpm exec tsc --build libs/contracts/tsconfig.lib.json libs/service-kit-ts/tsconfig.lib.json
