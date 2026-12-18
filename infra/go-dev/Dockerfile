# syntax=docker/dockerfile:1
# Base do estágio `dev` dos serviços Go (ADR 0082): as ferramentas, o kit, os
# contratos gerados e o cache do build das dependências. Uma cópia só, para
# todos os serviços; cada um acrescenta o próprio código. Quem monta é o Tilt
# (infra/services/Tiltfile). O contexto é a raiz do repositório.
#
# A produção não usa esta imagem. As versões são as mesmas do estágio `deps`
# dos Dockerfiles em apps/<serviço>/.
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c
COPY --from=bufbuild/buf:1.76.0@sha256:d81ef436d89faaffda2f5241ebccc9e4a5a9c3aed626a2dab1a54086b01487ed /usr/local/bin/buf /usr/local/bin/buf
COPY --from=sqlc/sqlc:1.31.1@sha256:70f53171d27b2424e9358869975455a6e955a5aa8e58a998a270a6e34e525537 /workspace/sqlc /usr/local/bin/sqlc
ENV GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	--mount=type=cache,id=go-build,target=/root/.cache/go-build \
	go install github.com/air-verse/air@v1.67.5
WORKDIR /repo
COPY libs/contracts libs/contracts
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
	--mount=type=cache,id=buf,target=/root/.cache/buf \
	cd libs/contracts && buf generate --template buf.gen.go.yaml
COPY libs/service-kit-go libs/service-kit-go
# Os módulos e o cache ficam na imagem, sem --mount. Compilar do zero usa perto
# de 2 GB, mais que o limite do Pod; com o cache, o air só recompila o que mudou.
RUN cd libs/service-kit-go && go build ./...
