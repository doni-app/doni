# syntax=docker/dockerfile:1
# Imagem do notification (ADR 0082). O contexto é a raiz do repositório:
#
#   docker build -f apps/notification/Dockerfile --target prod -t doni/notification .
#
# Estágios: dev (Tilt, sobre a base doni-go-dev), deps → build → prod (CI) e
# migrate (o Job das migrações, ADR 0022).

# A base do estágio dev. É um argumento para o Tilt não ligar o `migrate` a ela.
ARG GO_DEV=doni-go-dev

# ---- deps: Go, buf, sqlc e as dependências do notification ----
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS deps
# O código gerado (contratos e sqlc) fica fora do git (ADRs 0065 e 0071):
# gera aqui, nas versões do mise.toml.
COPY --from=bufbuild/buf:1.76.0@sha256:d81ef436d89faaffda2f5241ebccc9e4a5a9c3aed626a2dab1a54086b01487ed /usr/local/bin/buf /usr/local/bin/buf
COPY --from=sqlc/sqlc:1.31.1@sha256:70f53171d27b2424e9358869975455a6e955a5aa8e58a998a270a6e34e525537 /workspace/sqlc /usr/local/bin/sqlc
# Sem o go.work: cada go.mod tem os replace das libs, e a imagem não precisa
# dos outros serviços que o go.work lista.
ENV GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0
WORKDIR /repo
# Só os go.mod primeiro: a camada das dependências só muda quando eles mudam.
COPY libs/contracts/go.mod libs/contracts/go.sum libs/contracts/
COPY libs/service-kit-go/go.mod libs/service-kit-go/go.sum libs/service-kit-go/
COPY apps/notification/go.mod apps/notification/go.sum apps/notification/
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	cd apps/notification && go mod download
COPY libs/contracts libs/contracts
COPY libs/service-kit-go libs/service-kit-go
COPY apps/notification apps/notification
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	--mount=type=cache,id=buf,target=/root/.cache/buf \
	cd libs/contracts && buf generate --template buf.gen.go.yaml
RUN sqlc generate -f apps/notification/sqlc.yaml

# ---- dev: recompila a cada mudança (o Tilt sincroniza o código) ----
# A base (infra/go-dev/Dockerfile) é uma só para todos os serviços Go, montada
# pelo Tilt: traz as ferramentas, o kit e o cache do build das dependências.
FROM ${GO_DEV} AS dev
COPY apps/notification apps/notification
RUN sqlc generate -f apps/notification/sqlc.yaml
# Completa o cache com o que é só deste serviço, para o air compilar pouco no Pod.
RUN cd apps/notification && go build -o /dev/null ./cmd/notification
CMD ["air", "-c", "apps/notification/.air.toml"]

# ---- build: o binário estático ----
FROM deps AS build
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	--mount=type=cache,id=go-build,target=/root/.cache/go-build \
	cd apps/notification && go build -trimpath -ldflags="-s -w" -o /out/notification ./cmd/notification

# ---- migrate: as migrações, aplicadas por um Job antes do serviço (ADR 0022) ----
FROM arigaio/atlas:1.4.4-community@sha256:38526859039f286199373562f14183b8b017c0319b6fad1ae5476aff349cff0d AS migrate
COPY apps/notification/migrations /migrations

# ---- prod: só o binário, sem shell, usuário sem privilégios ----
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5 AS prod
COPY --from=build /out/notification /notification
EXPOSE 8080
ENTRYPOINT ["/notification"]
