---

status: aceita
date: 2026-12-11
---

# Um Dockerfile por serviço, com estágios `dev` e `prod`; imagens distroless

## Contexto e problema

Cada serviço precisa de uma imagem para a produção (Arm, [0029](0029-oracle-oke-em-sao-paulo.md)) e de uma para o ambiente local, onde o Tilt copia o código para o container a cada vez que se salva ([0027](0027-tilt-e-kind-no-ambiente-local.md)).

## Opções consideradas

- Um Dockerfile com estágios `dev` e `prod`
- Dois arquivos (`Dockerfile` e `Dockerfile.dev`)
- Sem container no dev, com o serviço rodando direto no computador

Para a imagem de produção:

- Distroless
- Debian slim

## Decisão

Escolhida: **um Dockerfile com estágios**. O Tilt usa `target: dev` (toolchain e modo watch) e o CI usa `target: prod`. Os dois partem do mesmo estágio de dependências.

Imagens de produção, sempre **sem root**:

| Linguagem   | Imagem                                                            |
| ----------- | ----------------------------------------------------------------- |
| TS          | `gcr.io/distroless/nodejs26-debian13`                             |
| Go          | `gcr.io/distroless/static-debian13`                               |
| Rust (M4)   | `gcr.io/distroless/cc-debian13`                                   |
| Elixir (M7) | `debian:13-slim` (a release do Erlang precisa de libs do sistema) |

### Consequências

- Bom: dev e prod nunca divergem nas dependências.
- Bom: a distroless não tem shell nem gerenciador de pacotes, então sobra menos falha de segurança para corrigir.
- Ruim: não dá para abrir um shell no container de produção. Para depurar, use `kubectl debug`.

## Mais informações

- No Go, o Tilt compila no computador e copia só o binário para o container.
