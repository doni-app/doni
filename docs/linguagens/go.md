# Go

Serviços: beneficiary, inventory, donation, payment, notification e reputation. Kit: `libs/service-kit-go` ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)).

Este guia lista as bibliotecas e ferramentas dos serviços em Go. As decisões de arquitetura, que valem para todas as linguagens, estão nos [ADRs](../adr/README.md).

**Para trocar uma biblioteca**, abra um PR que muda este arquivo e diga o porquê. O histórico do git é o registro. Se a troca atravessar serviços, for difícil de desfazer ou abrir exceção a um ADR, ela vira ADR ([critério](../adr/README.md#quando-escrever-um-adr)).

A coluna "Versão" é a da decisão. Depois que o código existe, vale o que está no `go.mod` (e no `mise.toml`, para as ferramentas).

## Resumo

| Para quê       | Escolha                                                 | Versão                      | Descartadas                                |
| -------------- | ------------------------------------------------------- | --------------------------- | ------------------------------------------ |
| Servidor HTTP  | `net/http` + connect-go                                 | connect v1.21.1             | chi, echo                                  |
| Banco          | `pgx/v5` + `otelpgx` + sqlc                             | v5.13.0 / v0.14.0 / v1.31.1 | `database/sql`                             |
| Lint e formato | golangci-lint (lista escolhida) + gofumpt               | v2.16.0 / v0.12.0           | só o padrão, tudo ligado                   |
| Testes         | `testing` + testify (`require`, `assert`) + fakes à mão | v1.12.1                     | só biblioteca padrão com `go-cmp`          |
| Kafka          | franz-go + `kotel`                                      | v1.22.4 / v1.7.1            | `confluent-kafka-go`, `segmentio/kafka-go` |
| Logs           | `log/slog` em JSON                                      | —                           | zap, zerolog                               |
| Configuração   | `caarlos0/env`                                          | v11.4.2                     | `os.Getenv` à mão, `envconfig`             |
| JWT            | `lestrrat-go/jwx`                                       | v3.5.1                      | `go-jose`                                  |

## Servidor HTTP

**Só `net/http`.** Desde o Go 1.22 o `ServeMux` entende método e caminho, e desde o 1.24 o `http.Protocols` liga HTTP/2 sem TLS, que o gRPC exige. O mesmo servidor atende Connect, gRPC e gRPC-Web.

```go
mux := http.NewServeMux()
mux.Handle(identityv1connect.NewIdentityServiceHandler(h, connect.WithInterceptors(validate.NewInterceptor())))
mux.HandleFunc("GET /livez", health.Live)
srv := &http.Server{Addr: ":8080", Handler: mux, Protocols: protocols} // HTTP/1.1 + HTTP/2 sem TLS
```

Também: `connectrpc.com/validate` v0.9.0 e `connectrpc.com/otelconnect` v0.12.0.

## Banco

**`pgx/v5` direto**, com `pgxpool`, o sqlc em `sql_package: pgx/v5` ([0022](../adr/0022-sql-primeiro-e-migracoes-com-atlas.md)) e o `otelpgx` para pôr cada consulta no rastro. Os tipos do Postgres (arrays, `jsonb`, `COPY`) funcionam sem adaptação.

- O sqlc e o golangci-lint entram pelo mise, como binários. Instalado com `go tool`, o sqlc compila código C (o parser do Postgres).

## Lint e formatação

**golangci-lint com uma lista escolhida** e **gofumpt**. Cada linter da lista pega um erro real:

| Linter                                                      | Pega                                                                                              |
| ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `errcheck`, `govet`, `staticcheck`, `unused`, `ineffassign` | o padrão                                                                                          |
| `depguard`                                                  | import proibido entre camadas ([0046](../adr/0046-arquitetura-hexagonal-com-habitos-da-clean.md)) |
| `errorlint`                                                 | erro comparado sem `errors.Is` ou `errors.As`                                                     |
| `exhaustive`                                                | `switch` num status do domínio que não cobre todos os casos                                       |
| `gosec`                                                     | falhas de segurança comuns                                                                        |
| `bodyclose`, `nilerr`                                       | esquecimentos clássicos                                                                           |

Os mais polêmicos (`wrapcheck`, `varnamelen`) ficam de fora.

## Testes

**`testing` com testify, só `require` e `assert`**, sem suítes nem mocks. As portas são substituídas por **fakes escritos à mão**: código comum, fácil de ler e de depurar. Integração com Testcontainers ([0036](../adr/0036-playwright-maestro-e-testcontainers.md)).

```go
func TestAcceptDonation_RejectsWhenNotPending(t *testing.T) {
    repo := fake.NewDonationRepository(donation.Accepted())
    _, err := command.AcceptDonation{Donations: repo}.Execute(ctx, in)
    require.ErrorIs(t, err, domain.ErrDonationNotPending)
}
```

## Kafka

Os serviços só consomem: publicar é pela outbox ([0020](../adr/0020-outbox-com-debezium.md)). **franz-go** é Go puro e ativo, então o binário continua estático e roda na `distroless/static`. O `confluent-kafka-go` exige CGO. O plugin `kotel` liga o OpenTelemetry. A inbox, as tentativas e a DLQ ([0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md)) ficam no kit.

## Logs

**`log/slog` com saída JSON**, sem dependência. O kit traz um handler pequeno que lê o `trace_id` e o `span_id` do `context` e os põe em cada linha ([0081](../adr/0081-logs-em-json-sem-dados-pessoais.md)).

## Configuração

**`caarlos0/env`**, com a configuração descrita numa struct ([0080](../adr/0080-configuracao-por-variaveis-de-ambiente.md)).

```go
type Config struct {
    Port         int      `env:"PORT" envDefault:"8080"`
    DatabaseURL  string   `env:"DATABASE_URL,required"`
    KafkaBrokers []string `env:"KAFKA_BROKERS,required"`
}
cfg, err := env.ParseAs[Config]() // faltou uma → erro dizendo qual
```

## JWT

**`lestrrat-go/jwx`** ([0083](../adr/0083-servicos-validam-o-jwt.md)), que já traz um cache das chaves (JWKS) que se atualiza sozinho. A troca de chave do Zitadel não derruba nada. A validação fica no kit.
