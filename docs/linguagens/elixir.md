# Elixir (Phoenix)

Serviço: communication (código no M7). Kit: `libs/service-kit-elixir`, no M7 ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)).

A estrutura do Elixir está nos ADRs: Erlang e Elixir num `mise.toml` local ([0092](../adr/0092-erlang-e-elixir-num-mise-local.md)), chat entre pods com cluster Erlang ([0093](../adr/0093-chat-entre-pods-com-cluster-erlang.md)) e gRPC com uma porta própria se for preciso ([0094](../adr/0094-grpc-no-communication.md)). As migrações são do Atlas ([0022](../adr/0022-sql-primeiro-e-migracoes-com-atlas.md)): o Ecto só tem os schemas que leem e gravam, e ninguém roda `mix ecto.gen.migration`.

Este guia lista as bibliotecas e ferramentas dos serviços em Elixir. As decisões de arquitetura, que valem para todas as linguagens, estão nos [ADRs](../adr/README.md).

**Para trocar uma biblioteca**, abra um PR que muda este arquivo e diga o porquê. O histórico do git é o registro. Se a troca atravessar serviços, for difícil de desfazer ou abrir exceção a um ADR, ela vira ADR ([critério](../adr/README.md#quando-escrever-um-adr)).

A coluna "Versão" é a da decisão. Depois que o código existe, vale o que está no `mix.exs`.

Versões conferidas em 2026-12-13; conferir de novo no início do M7, quando o código do communication começar.

## Resumo

| Para quê       | Escolha                                                  | Versão          | Descartadas       |
| -------------- | -------------------------------------------------------- | --------------- | ----------------- |
| Web e chat     | Phoenix + Bandit, Channels, Presence                     | 1.8.17 / 1.15.0 | —                 |
| Banco          | `ecto_sql` + `postgrex`                                  | 3.15.0 / 0.23.0 | —                 |
| Kafka          | Broadway + `broadway_kafka` (`brod` por baixo)           | 1.3.1 / 0.7.2   | `brod` direto     |
| Logs e rastros | `logger_json` + `opentelemetry`                          | 7.0.4 / 1.7.0   | —                 |
| Configuração   | `config/runtime.exs` com `System.fetch_env!/1`           | —               | Vapor e similares |
| JWT            | `joken` + `joken_jwks`                                   | 2.8.0 / 1.8.0   | `jose` direto     |
| Lint e formato | `mix format` + Credo `--strict` + `--warnings-as-errors` | Credo 1.7.19    | Dialyzer, Styler  |
| Testes         | ExUnit + Mox + Ecto SQL Sandbox + Testcontainers         | 1.3.2 / 2.4.0   | fakes à mão       |

## Kafka

**Broadway com `broadway_kafka`**: concorrência, contrapressão e confirmação das mensagens já vêm prontas. A inbox, as tentativas e a DLQ ([0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md)) ficam no kit, como um pipeline Broadway. O serviço só escreve o handler.

## Logs e rastros

**`logger_json`** como formatador do `Logger`, com os campos do formato comum ([0081](../adr/0081-logs-em-json-sem-dados-pessoais.md)), e **`opentelemetry`** com as instrumentações de Phoenix, Bandit e Ecto. O `trace_id` entra em cada linha pelos metadados do `Logger`.

- Atenção: o `opentelemetry_ecto` está sem versão nova desde 2024. Se no M7 ele não funcionar com o Ecto atual, as consultas ficam fora do rastro até alguém resolver.
- Versões: `opentelemetry_exporter` 1.11.0, `opentelemetry_phoenix` 2.0.1, `opentelemetry_bandit` 0.3.0, `opentelemetry_ecto` 1.2.0.

## Configuração

O jeito padrão das releases do Elixir, sem biblioteca: `config/runtime.exs` com `System.fetch_env!("DATABASE_URL")` ([0080](../adr/0080-configuracao-por-variaveis-de-ambiente.md)). Se faltar uma variável, o serviço não sobe e diz qual faltou. As bibliotecas que existiam para isso foram abandonadas.

## JWT

**`joken` com `joken_jwks`** ([0083](../adr/0083-servicos-validam-o-jwt.md)), que já traz o cache das chaves e a atualização periódica. Fica no kit.

## Lint e formatação

**`mix format`, Credo em modo `--strict` e `mix compile --warnings-as-errors`**. Desde o Elixir 1.20 o compilador também checa tipos, e esses avisos também viram erro. O Dialyzer pega mais, mas é lento, e boa parte do que ele pega o compilador já pega. O Styler reescreve o código e às vezes briga com o Credo.

## Testes

As portas são _behaviours_ com `@callback` ([0053](../adr/0053-convencoes-de-nomes.md)). Nos testes de unidade, **ExUnit com Mox**, o costume da comunidade: o Mox só cria um falso para um behaviour que existe e confere se as funções foram chamadas. Na integração, **Ecto SQL Sandbox** com um Postgres de verdade, via Testcontainers.

```elixir
Mox.defmock(MessageRepositoryMock, for: Communication.Ports.MessageRepository)

test "não envia em conversa fechada" do
  expect(MessageRepositoryMock, :get_conversation, fn _ -> {:ok, closed_conversation()} end)
  assert {:error, :conversation_closed} = SendMessage.execute(input)
end
```

É diferente dos fakes à mão do Go e do Rust. O [0052](../adr/0052-pastas-dentro-dos-servicos.md) já diz que cada linguagem segue o próprio costume, com a mesma ideia.
