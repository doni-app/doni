# syntax=docker/dockerfile:1
# Imagem do beneficiary (ADR 0082). O contexto é a raiz do repositório:
#
#   docker build -f apps/beneficiary/Dockerfile --target prod -t doni/beneficiary .
#
# Estágios: deps → dev (Tilt), deps → build → prod (CI) e migrate (o Job das
# migrações, ADR 0022).

# ---- deps: Go, buf e as dependências do beneficiary ----
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS deps
# O código gerado dos contratos fica fora do git (ADR 0071): gera aqui, na
# versão do mise.toml. Na primeira consulta SQL, entra o sqlc, como no
# apps/notification.
COPY --from=bufbuild/buf:1.76.0@sha256:d81ef436d89faaffda2f5241ebccc9e4a5a9c3aed626a2dab1a54086b01487ed /usr/local/bin/buf /usr/local/bin/buf
# Sem o go.work: cada go.mod tem os replace das libs, e a imagem não precisa
# dos outros serviços que o go.work lista.
ENV GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0
WORKDIR /repo
# Só os go.mod primeiro: a camada das dependências só muda quando eles mudam.
COPY libs/contracts/go.mod libs/contracts/go.sum libs/contracts/
COPY libs/service-kit-go/go.mod libs/service-kit-go/go.sum libs/service-kit-go/
COPY apps/beneficiary/go.mod apps/beneficiary/go.sum apps/beneficiary/
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	cd apps/beneficiary && go mod download
COPY libs/contracts libs/contracts
COPY libs/service-kit-go libs/service-kit-go
COPY apps/beneficiary apps/beneficiary
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	--mount=type=cache,id=buf,target=/root/.cache/buf \
	cd libs/contracts && buf generate --template buf.gen.go.yaml

# ---- dev: recompila a cada mudança (o Tilt sincroniza o código) ----
FROM deps AS dev
RUN --mount=type=cache,id=go-build,target=/root/.cache/go-build \
	go install github.com/air-verse/air@v1.67.5
# Os módulos e o cache do build ficam na imagem. Compilar do zero usa perto de
# 2 GB, mais que o limite do Pod; com o cache, o air só recompila o que mudou.
RUN cd apps/beneficiary && go mod download && go build -o /dev/null ./cmd/beneficiary
CMD ["air", "-c", "apps/beneficiary/.air.toml"]

# ---- build: o binário estático ----
FROM deps AS build
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	--mount=type=cache,id=go-build,target=/root/.cache/go-build \
	cd apps/beneficiary && go build -trimpath -ldflags="-s -w" -o /out/beneficiary ./cmd/beneficiary

# ---- migrate: as migrações, aplicadas por um Job antes do serviço (ADR 0022) ----
FROM arigaio/atlas:1.4.4-community@sha256:38526859039f286199373562f14183b8b017c0319b6fad1ae5476aff349cff0d AS migrate
COPY apps/beneficiary/migrations /migrations

# ---- prod: só o binário, sem shell, usuário sem privilégios ----
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5 AS prod
COPY --from=build /out/beneficiary /beneficiary
EXPOSE 8080
ENTRYPOINT ["/beneficiary"]
