---

status: aceita
date: 2026-12-14
---

# Erlang e Elixir num `mise.toml` local, só nas pastas do Elixir

## Contexto e problema

O communication (Elixir, M7) precisa do Erlang/OTP e do Elixir. No Linux, o mise costuma compilar o Erlang na instalação, o que leva vários minutos. As outras ferramentas ficam no `mise.toml` da raiz ([0042](0042-mise-para-versoes-das-ferramentas.md)).

## Opções consideradas

- No `mise.toml` da raiz, como Go e Rust
- Num `mise.toml` próprio em `apps/communication/` e em `libs/service-kit-elixir/`

## Decisão

Escolhida: **um `mise.toml` local** em `apps/communication/` e em `libs/service-kit-elixir/`, com as mesmas duas linhas (`erlang` e `elixir`). O mise só instala quando alguém entra nessas pastas.

| Quem            | O que roda                    | Precisa do Erlang no computador?                                                                      |
| --------------- | ----------------------------- | ----------------------------------------------------------------------------------------------------- |
| Qualquer dev    | `mise run dev --profile tudo` | Não: o Elixir roda no estágio `dev` da imagem ([0082](0082-um-dockerfile-com-estagios-dev-e-prod.md)) |
| Dev de TS ou Go | `nx affected -t test`         | Não, a menos que mude o communication                                                                 |
| Dev do Elixir   | editor, `mix test`, Credo     | Sim, instalado na primeira vez que entra na pasta                                                     |
| Qualquer dev    | `nx run-many -t test --all`   | Sim: o target do communication chama o `mix`                                                          |
| CI              | job do communication          | Só nesse job                                                                                          |

### Consequências

- Bom: quem só mexe em TS ou Go nunca compila o Erlang.
- Bom: subir o projeto inteiro com um comando não muda: o Erlang vem dentro da imagem.
- Atenção: as versões aparecem em dois arquivos. O Renovate atualiza os dois juntos.
- Atenção: rodar **todos** os testes do monorepo instala o Erlang na primeira vez. Fica escrito no CONTRIBUTING.

## Mais informações

- É a única exceção ao `mise.toml` da raiz, por causa do custo da instalação.
- Versões conferidas em 2026-12-13; conferir de novo no início do M7, quando o código do communication começar.
- Versões na decisão: Erlang/OTP 29.2 e Elixir 1.20.5.
