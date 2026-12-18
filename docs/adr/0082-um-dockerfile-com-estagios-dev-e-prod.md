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

- No Go, o Tilt copia o código e o air compila dentro do container, como o `node --watch` no TS.
- **Edição (2026-12-18):** a imagem `dev` do Go leva o cache do build. Compilar o notification do zero usou 1,8 GB de memória e derrubou o Pod (limite de 512 Mi). Com o cache, só o que mudou é compilado: perto de 380 MB e de 1 a 3 s. Dentro do Pod, com o air e o processo antigo, encostou nos 512 Mi, então o Tilt sobe o limite dos serviços Go para 1 Gi. Custava uns 550 MB a mais por imagem (a edição seguinte resolve).
- **Edição (2026-12-18), base comum do Go:** o estágio `dev` dos serviços Go parte de uma imagem só, a `doni-go-dev` (`infra/go-dev/Dockerfile`), com as ferramentas, o kit, os contratos gerados e o cache do build das dependências. Antes, cada um dos 7 serviços guardava a própria cópia (uns 1,2 GB); agora a parte só dele tem de 2 a 9 MB.
  - Quem monta a base é o Tilt. O estágio `prod` não a usa, então o CI não precisa dela. Em troca, as versões do Go, do buf e do sqlc aparecem nos dois lugares.
  - A base é o argumento `GO_DEV` do Dockerfile. O `migrate` recebe outro valor: senão, o Tilt refaria a base e o Job a cada mudança no kit.
  - Alternativa recusada: deixar uma cópia por serviço e só avisar na documentação.
- **Edição (2026-12-18), base comum do TypeScript:** os 4 serviços TS seguem o mesmo desenho, com a `doni-ts-dev` (`infra/ts-dev/Dockerfile`) e o argumento `TS_DEV`. Ela traz as dependências de todos os `apps/`, o kit e os contratos compilados. A parte só de cada serviço caiu de 1,2 GB para 1 MB.
  - Salvar no kit recompila o kit e o serviço dentro do Pod e passava dos 512 Mi (pico de 689 MiB antes da base, 601 depois, sem contar o serviço). O Tilt sobe o limite dos serviços TS para 1 Gi, como no Go.
