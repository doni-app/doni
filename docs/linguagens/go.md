# Go

Serviços: beneficiary, inventory, donation, payment, notification e reputation. Kit: `libs/service-kit-go` ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)).

Este guia lista as bibliotecas e ferramentas dos serviços em Go. As decisões de arquitetura, que valem para todas as linguagens, estão nos [ADRs](../adr/README.md).

**Para trocar uma biblioteca**, abra um PR que muda este arquivo e diga o porquê. O histórico do git é o registro. Se a troca atravessar serviços, for difícil de desfazer ou abrir exceção a um ADR, ela vira ADR ([critério](../adr/README.md#quando-escrever-um-adr)).

A coluna "Versão" é a da decisão. Depois que o código existe, vale o que está no `go.mod` (e no `mise.toml`, para as ferramentas).

## Resumo

| Para quê            | Escolha                                                           | Versão                      | Descartadas                                |
| ------------------- | ----------------------------------------------------------------- | --------------------------- | ------------------------------------------ |
| Servidor HTTP       | `net/http` + connect-go v2                                        | connect v2.2.0              | chi, echo; connect-go v1                   |
| Banco               | `pgx/v5` + `otelpgx` + sqlc                                       | v5.13.0 / v0.14.0 / v1.31.1 | `database/sql`                             |
| Lint e formato      | golangci-lint (lista escolhida) + gofumpt                         | v2.16.0 / v0.12.0           | só o padrão, tudo ligado                   |
| Testes              | `testing` + testify (`require`, `assert`) + fakes à mão           | v1.12.1                     | só biblioteca padrão com `go-cmp`          |
| Testes com infra    | testcontainers-go, pelo `kittest` do kit                          | v0.45.0                     | —                                          |
| Kafka               | franz-go + `kotel`                                                | v1.22.4 / v1.7.1            | `confluent-kafka-go`, `segmentio/kafka-go` |
| Logs                | `log/slog` em JSON                                                | —                           | zap, zerolog                               |
| Configuração        | `caarlos0/env`                                                    | v11.4.2                     | `os.Getenv` à mão, `envconfig`             |
| JWT                 | `lestrrat-go/jwx`                                                 | v3.5.1                      | `go-jose`                                  |
| UUIDv7              | pacote `uuid` da biblioteca padrão (Go 1.27)                      | —                           | `google/uuid`                              |
| Rastreio e métricas | OpenTelemetry + `autoexport` + `otelconnect`, `otelpgx` e `kotel` | v1.48.0 / v0.73.0 / v0.12.1 | `otelhttp` no servidor                     |

## O kit

O `libs/service-kit-go` traz as peças comuns, uma por pacote ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)). O serviço importa só o que usa:

```
domainerr  erros de domínio: NotFound, Rule, PermissionDenied (0056)
id         ids tipados com UUIDv7 (0051) e o UserID, o sub do Zitadel (0095)
usecase    UseCase[I,O], Instrumented e a porta UnitOfWork (0046, 0055)
rpcerr     erro → código do ConnectRPC
config     caarlos0/env com PORT e LOG_LEVEL de base (0080)
logging    slog em JSON com trace_id, sem dados pessoais (0081)
telemetry  OpenTelemetry pelas variáveis OTEL_* (0031)
health     /livez e /readyz (0079)
auth       JWT do Zitadel; auth.CurrentUser(ctx) (0083)
postgres   pool com otelpgx e a transação no context (0055)
outbox     schema.sql e outbox.Row(evento) (0020)
consumer   franz-go com inbox, três tentativas e DLQ (0078)
server     net/http com ConnectRPC, interceptors e desligamento limpo
kittest    Postgres e Kafka de verdade nos testes (0036) e tokens de teste
```

Só `domainerr` e `id` podem entrar no `domain/` dos serviços: não dependem de nada fora da biblioteca padrão. O `depguard` confere.

## Servidor HTTP

**Só `net/http`.** Desde o Go 1.22 o `ServeMux` entende método e caminho, e desde o 1.24 o `http.Protocols` liga HTTP/2 sem TLS, que o gRPC exige. O mesmo servidor atende Connect, gRPC e gRPC-Web.

**connect-go v2** (`connectrpc.com/connect/v2`). O protocolo na rede é o mesmo do v1, então o TS (connect-es), o Envoy e os apps não mudam nada. No v2, o código gerado recebe e devolve a mensagem direto, os handlers ficam num `connect.Server`, e o HTTP é uma camada à parte (`connecthttp`):

```go
// O handler: sem connect.Request nem connect.Response.
func (h *Handler) GetMe(ctx context.Context, req *identityv1.GetMeRequest) (*identityv1.GetMeResponse, error)

// O que o server.New do kit faz por dentro:
rpc := connect.NewServer(otelconnect, rpcerr, auth, validate) // interceptors, na ordem
identityv1connect.RegisterIdentityServiceHandler(rpc, h)      // o Register do serviço
connecthttp.Mount(mux, rpc)                                   // ao lado de /livez e /readyz
```

Também: `connectrpc.com/validate` v0.9.0 e `connectrpc.com/otelconnect` v0.12.1, que aceitam v1 e v2 (por isso o v1 ainda aparece como dependência indireta no `go.mod`). O `server.New` do kit monta tudo isso; o serviço só registra os handlers em `Options.Register`.

Cada RPC passa pelos interceptors nesta ordem: `otelconnect` (o span) → `rpcerr` (erro → código) → `auth` (JWT) → protovalidate. O handler só devolve o erro do caso de uso: o `rpcerr` traduz o erro de domínio e troca qualquer outro por `internal`, sem detalhes. Um erro que veio de outro serviço também vira `internal`: o handler deve traduzir o que espera receber.

O que o v2 dá de graça, e o kit usa:

- **O auth roda antes de o corpo ser lido.** Um pedido sem token é recusado sem o servidor decodificar a mensagem.
- **Até 4 MiB por mensagem**; acima disso, `resource_exhausted`. O `Options.ReadMaxBytes` muda o limite de um serviço. Arquivos e imagens não passam por RPC.
- **Só um `connect.Error` criado por nós leva mensagem ao cliente.** Para guardar o erro original no servidor (para `errors.Is` e o log), use `connect.NewError(código, "mensagem").WithCause(err)`.

Só o `otelconnect` cria spans no servidor. Com o `otelhttp` junto, cada RPC teria dois, e o `/livez` geraria rastro a cada sonda do Kubernetes.

## Banco

**`pgx/v5` direto**, com `pgxpool`, o sqlc em `sql_package: pgx/v5` ([0022](../adr/0022-sql-primeiro-e-migracoes-com-atlas.md)) e o `otelpgx` para pôr cada consulta no rastro. Os tipos do Postgres (arrays, `jsonb`, `COPY`) funcionam sem adaptação.

- O sqlc e o golangci-lint entram pelo mise, como binários. Instalado com `go tool`, o sqlc compila código C (o parser do Postgres).

**A transação viaja no `context`.** O repositório não recebe transação: pega a conexão com `postgres.Conn(ctx, pool)`, que devolve a transação do `ctx` se houver, ou o pool. O `Save` abre a própria com `Transactor.Do`, que entra numa de fora se ela existir. Assim o consumidor do Kafka põe a inbox e o caso de uso na mesma transação ([0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md)), e a porta `usecase.UnitOfWork` ([0055](../adr/0055-repositorio-e-transacao-por-agregado.md)) é o mesmo `Transactor`.

```
consumidor: BEGIN ─▶ ctx com tx ─▶ INSERT inbox ─▶ caso de uso ─▶ repo.Save(ctx)
                                                                    │
                             Transactor.Do vê a tx no ctx ◀─────────┘  (e não abre outra)
consumidor: COMMIT
```

## Lint e formatação

**golangci-lint com uma lista escolhida** e **gofumpt**, configurados em `.golangci.yml`. O target `lint` do Nx roda o golangci-lint, que também confere o gofumpt; o Lefthook formata os `.go` do commit com o gofumpt. Cada linter da lista pega um erro real:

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

**`testing` com testify, só `require` e `assert`**, sem suítes nem mocks. As portas são substituídas por **fakes escritos à mão**: código comum, fácil de ler e de depurar. Integração com Testcontainers ([0036](../adr/0036-playwright-maestro-e-testcontainers.md)), pelo pacote `kittest` do kit:

- `kittest.Postgres(t, schemas...)`: `postgres:18.7-alpine`, um container por binário de teste e um database novo por chamada.
- `kittest.Kafka(t)`: `apache/kafka-native:4.4.0`, o mesmo Kafka do Strimzi 1.4, sobe em ~1 s. O módulo Kafka do testcontainers-go só aceita imagens da Confluent, por isso o container é montado no `kittest`.
- `kittest.NewIssuer(t)`: faz o papel do Zitadel. `issuer.AuthOptions()` vai no `server.Options.Auth`, `issuer.Token(t, sub)` assina um token e `kittest.WithToken(ctx, token)` põe o header no próximo RPC.

**Os handlers são testados sem rede.** O `srv.Client()` do kit liga um cliente direto ao servidor (`connectinprocess`), passando pelos mesmos interceptors: auth, protovalidate e a tradução de erros. Sem porta, sem `httptest`. O que só existe no HTTP (o header de verdade, `/livez` e `/readyz`, gRPC sobre HTTP/2, o limite de tamanho) o kit já testa por HTTP.

```go
client := identityv1connect.NewIdentityServiceClient(srv.Client())
ctx := kittest.WithToken(t.Context(), issuer.Token(t, "345377791925026818"))
res, err := client.GetMe(ctx, &identityv1.GetMeRequest{})
```

```go
func TestAcceptDonation_RejectsWhenNotPending(t *testing.T) {
    repo := fake.NewDonationRepository(donation.Accepted())
    _, err := command.AcceptDonation{Donations: repo}.Execute(ctx, in)
    require.ErrorIs(t, err, domain.ErrDonationNotPending)
}
```

## Kafka

Os serviços só consomem: publicar é pela outbox ([0020](../adr/0020-outbox-com-debezium.md)). **franz-go** é Go puro e ativo, então o binário continua estático e roda na `distroless/static`. O `confluent-kafka-go` exige CGO. O plugin `kotel` continua o rastro do `traceparent` do evento. A inbox, as tentativas e a DLQ ([0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md)) ficam no `consumer` do kit: o serviço só escreve um handler por `ce_type`.

- Erro de domínio e evento que não decodifica (ou sem `ce_id`) vão direto para a DLQ: repetir não muda o resultado.
- O consumidor processa um evento por vez, de todas as partições. Basta para o volume do Doni; se um serviço precisar de mais, o kit passa a processar por partição.
- Um grupo novo começa do início do tópico, para não perder o que foi publicado antes do primeiro deploy.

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

**`lestrrat-go/jwx`** ([0083](../adr/0083-servicos-validam-o-jwt.md)), que já traz um cache das chaves (JWKS) que se atualiza sozinho. A validação fica no kit (`auth`).

- O serviço sobe mesmo com o Zitadel fora do ar: as chaves chegam em segundo plano, e até lá os pedidos com token recebem `unavailable`.
- Um token assinado com uma chave desconhecida (o Zitadel trocou a chave) faz o cache buscar de novo, no máximo uma vez a cada 30 s.
- As chaves do JWKS precisam ter o campo `alg`: o jwx não confia no `alg` do token. O Zitadel publica com `alg`.
- Um token cujo `sub` não é um id do Zitadel (só dígitos) recebe `unauthenticated` ([0095](../adr/0095-id-do-usuario-e-o-sub-do-zitadel.md)).

## Ids

**O pacote `uuid` da biblioteca padrão**, que chegou no Go 1.27. O `uuid.NewV7()` garante ordem crescente mesmo dentro do mesmo milissegundo (o `randomUUIDv7` do Node não garante). O tipo de cada agregado é um genérico com uma etiqueta:

```go
type donation struct{}
type DonationID = id.ID[donation] // não se mistura com CampaignID
```

O usuário é a exceção ([0095](../adr/0095-id-do-usuario-e-o-sub-do-zitadel.md)): o id dele é o `sub` do Zitadel, um número em texto. O tipo é `id.UserID`, que vem pronto do `auth.CurrentUser(ctx)`; de um evento ou do banco, use `id.ParseUserID`. Por isso o `AggregateID` da outbox é `string`: passe `donationID.String()` ou `userID.String()`.

## Rastreio e métricas

O `telemetry.Start` lê os exportadores das variáveis `OTEL_*` padrão com o `autoexport` (`OTEL_TRACES_EXPORTER=console` mostra os spans no terminal). Os nomes do `usecase.Instrumented` são os mesmos do kit TS (`use_case <Nome>`, `doni.use_case.duration`), para os painéis do Grafana servirem às duas linguagens. Os logs não passam pelo OTel: saem no stdout ([0081](../adr/0081-logs-em-json-sem-dados-pessoais.md)).
