# Go

Serviços: beneficiary, inventory, donation, payment, notification, reputation e search. Kit: `libs/service-kit-go` ([0061](../adr/0061-kits-compartilhados-dos-servicos.md)).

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
| Recarga no dev      | air, só no estágio `dev` do Dockerfile                            | v1.67.5                     | Tilt reconstruindo a imagem                |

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
page       paginação por cursor: tamanho e token (0096)
kittest    Postgres, Kafka, migrações, eventos e tokens de verdade nos testes (0036)
```

Só `domainerr` e `id` podem entrar no `domain/` dos serviços: não dependem de nada fora da biblioteca padrão. O `depguard` confere.

## O modelo: notification

O `apps/notification` é o serviço Go para copiar ([0076](../adr/0076-esqueletos-dos-servicos-antes-das-issues.md)). Ele consome o `UserRegistered`, cria uma notificação de boas-vindas pendente e lista as notificações de quem está logado.

```
apps/notification/
├── cmd/notification/main.go       lê a config, liga o OTel e chama app.Run
├── internal/
│   ├── domain/notification/        Notification (agregado): NewWelcome, Rehydrate, MarkSent, MarkFailed
│   ├── application/
│   │   ├── port/                   NotificationRepository, NotificationReader, Clock
│   │   ├── command/                create_welcome.go (+ _test.go ao lado)
│   │   ├── query/                  list_my_notifications.go
│   │   └── fake/                   portas em memória para os testes
│   ├── entrypoint/
│   │   ├── kafka/                  UserRegistered → CreateWelcome
│   │   └── rpc/                    NotificationService (ConnectRPC)
│   ├── infrastructure/
│   │   ├── postgres/               schema.sql, queries/, repositório e leitor; db/ é do sqlc
│   │   └── clock/
│   └── app/                        monta tudo; Run(ctx, cfg, overrides) (+ teste do serviço inteiro)
├── migrations/                     Atlas (versionadas)
├── sqlc.yaml, atlas.hcl, .air.toml
└── Dockerfile
```

```
Kafka doni.identity.v1 ──▶ consumer (kit: inbox, tentativas, DLQ) ──▶ entrypoint/kafka ──▶ CreateWelcome ──┐
app/web ──▶ server (kit: auth, protovalidate, erros) ──▶ entrypoint/rpc ──▶ ListMyNotifications ──────────┤
                                                                                     infrastructure/postgres
```

- **Agregado** ([0045](../adr/0045-ddd-tatico-onde-ha-regra.md), [0054](../adr/0054-factories-no-agregado.md)): campos privados, `NewWelcome` (cria, gera o id) e `Rehydrate` (do banco, sem regras). A regra é a troca de estado: só uma notificação `pending` vira `sent` ou `failed` (`ErrNotPending`). O `IsNew()` diz ao repositório se é insert ou update.
- **Pacote por agregado:** `notification.ID`, `notification.NewWelcome`, `notification.ErrNotPending`. O id é `id.ID[tag]` com a etiqueta privada; de fora, `notification.ParseID`.
- **Camadas:** o `depguard` barra, em `internal/domain/`, tudo fora da biblioteca padrão, do `domainerr`, do `id` e do próprio domínio; em `internal/application/`, pgx, connect, franz-go e os contratos gerados ([0046](../adr/0046-arquitetura-hexagonal-com-habitos-da-clean.md)). Os testes do domínio podem usar testify.
- **Entradas finas:** `entrypoint/kafka` e `entrypoint/rpc` só traduzem (evento ou pedido → Input; Output → resposta). O pacote do RPC se chama `rpc`, e não `connect`, para não brigar com o pacote do connect-go.
- **Idempotência:** a inbox ignora o mesmo evento. A boas-vindas repetida (o seed rodando de novo, com outro `ce_id`) é `ON CONFLICT DO NOTHING` num índice único: sem linha inserida, o repositório devolve `ErrWelcomeAlreadyExists`, e o `CreateWelcome` não faz nada. Um erro de chave única abortaria a transação da inbox.
- **Montagem:** `app.Run` cria pool, casos de uso (com `usecase.Instrumented`), consumidor e servidor, e roda os dois até o `ctx` acabar. Se um parar com erro, o outro para também, e o pod reinicia. Os testes chamam o mesmo `Run`, com `Overrides` (porta, tópico, tokens de teste).

## Paginação

Cursor opaco, `page_size` (0 = 20, no máximo 50) e `page_token` ([0096](../adr/0096-paginacao-por-cursor.md)), com o pacote `page` do kit:

```go
// entrypoint/rpc: token ↔ cursor tipado
var after cursor // struct{ LastID notification.ID }
hasAfter, err := page.DecodeToken(req.GetPageToken(), &after) // erro → invalid_argument PAGE_TOKEN_INVALID
in := query.ListMyNotificationsInput{UserID: user.ID, Size: page.Size(req.GetPageSize())}

// query: busca Size+1 e corta
rows, err := q.Notifications.ListByUser(ctx, in.UserID, in.After, in.Size+1)
items, more := page.Trim(rows, in.Size)
```

```sql
-- O índice (user_id, id DESC) atende: UUIDv7 em ordem decrescente = mais nova primeiro.
WHERE user_id = $1 AND ($2::uuid IS NULL OR id < $2) ORDER BY id DESC LIMIT $3
```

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

**SQL primeiro, migrações com o Atlas** ([0022](../adr/0022-sql-primeiro-e-migracoes-com-atlas.md)). O `schema.sql` do serviço diz como o banco deve ficar; o Atlas escreve a migração e o sqlc gera o Go das consultas:

```
schema.sql + inbox.sql do kit ──db:schema──▶ tmp/schema.sql ──db:diff──▶ migrations/*.sql + atlas.sum (versionados)
schema.sql + queries/*.sql ──db:generate (sqlc)──▶ internal/infrastructure/postgres/db/ (fora do git)
```

| Comando                                    | O que faz                                                       |
| ------------------------------------------ | --------------------------------------------------------------- |
| `nx run notification:db:generate`          | gera o código do sqlc (o `test`, o `lint` e o `build` já rodam) |
| `nx run notification:db:diff --name=add_x` | escreve a migração do que mudou no `schema.sql`                 |
| `nx run notification:db:lint`              | avisa de mudança destrutiva na última migração                  |
| `nx run notification:db:validate`          | confere o `atlas.sum`                                           |

- O `db:schema` junta o `schema.sql` com a `inbox.sql` do kit, porque o Atlas Community só lê um arquivo.
- O código do sqlc fica fora do git, como o dos contratos ([0065](../adr/0065-arquivos-gerados-fora-do-git.md)). Depois de clonar, o primeiro `nx test` ou `nx lint` gera. No editor, rode `nx run <serviço>:db:generate` uma vez.
- No `sqlc.yaml`, `uuid` vira o `uuid.UUID` da biblioteca padrão e `timestamptz` vira `time.Time`.
- `kind` e `status` são `text` com `CHECK`, e não enum do Postgres: um valor novo é só mudar o `CHECK`.

**A transação viaja no `context`.** O repositório não recebe transação: pega a conexão com `postgres.Conn(ctx, pool)`, que devolve a transação do `ctx` se houver, ou o pool. Um `Save` que grava mais de uma linha abre a própria com `Transactor.Do`, que entra numa de fora se ela existir. Assim o consumidor do Kafka põe a inbox e o caso de uso na mesma transação ([0078](../adr/0078-consumo-de-eventos-com-inbox-e-dlq.md)), e a porta `usecase.UnitOfWork` ([0055](../adr/0055-repositorio-e-transacao-por-agregado.md)) é o mesmo `Transactor`.

```
consumidor: BEGIN ─▶ ctx com tx ─▶ INSERT inbox ─▶ caso de uso ─▶ repo.Save(ctx)
                                                                    │
                             Transactor.Do vê a tx no ctx ◀─────────┘  (e não abre outra)
consumidor: COMMIT
```

## Build e imagem

Um Dockerfile por serviço, com os estágios `dev` e `prod` ([0082](../adr/0082-um-dockerfile-com-estagios-dev-e-prod.md)). O contexto é a raiz do repositório, porque o serviço usa o kit e os contratos:

```
deps   golang:1.27.5 + buf e sqlc copiados das imagens oficiais; go mod download; gera o Go dos contratos e do sqlc
 └─ build  go build -trimpath, CGO_ENABLED=0
      └─ prod   distroless/static:nonroot, só o binário (~60 MB)

doni-go-dev   infra/go-dev/Dockerfile: ferramentas, air, kit, contratos e o cache do build; uma para todos os serviços
 └─ dev    + o código do serviço; o air recompila e reinicia a cada .go ou .sql salvo (o Tilt sincroniza os arquivos)
```

- **`GOWORK=off`** dentro da imagem: o `go.work` lista todos os serviços, e a imagem só tem um. Os `replace` do `go.mod` acham o kit e os contratos.
- **Só o Go dos contratos:** o `buf.gen.go.yaml` gera o Go sem precisar do Node; o `buf.gen.ts.yaml` fica para o lado TypeScript.
- Fora do Docker, `nx run notification:build` gera o binário estático em `apps/notification/dist/` e `nx run notification:serve` roda com `go run`.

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

- `kittest.Postgres(t, schemas...)`: `postgres:19.0-alpine`, um container por binário de teste e um database novo por chamada.
- `kittest.Kafka(t)`: `apache/kafka-native:4.4.0`, o mesmo Kafka do Strimzi 1.4, sobe em ~1 s. O módulo Kafka do testcontainers-go só aceita imagens da Confluent, por isso o container é montado no `kittest`.
- `kittest.Migrations(t, "../../migrations")`: os `.sql` das migrações, para o `kittest.Postgres` montar o mesmo banco do cluster, sem o binário do Atlas.
- `kittest.CloudEvent(t, tópico, chave, id, evento)` e `kittest.Produce(t, broker, registros...)`: publicam como a outbox publica, com o envelope nos headers.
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

O handler fica em `internal/entrypoint/kafka`, um mapa `ce_type → handler` (o `ce_type` é o nome completo da mensagem no `.proto`, [0053](../adr/0053-convencoes-de-nomes.md)). Ele decodifica, traduz para o Input e chama o caso de uso. Um tipo sem handler é ignorado.

```go
func userRegistered(createWelcome usecase.UseCase[command.CreateWelcomeInput, command.CreateWelcomeOutput]) consumer.Handler {
    return func(ctx context.Context, m consumer.Message) error {
        var e identityv1.UserRegistered
        if err := consumer.Decode(m, &e); err != nil {
            return err // não decodifica: o kit já manda para a DLQ
        }
        userID, err := id.ParseUserID(e.GetUserId())
        if err != nil {
            return consumer.Permanent(err) // repetir não conserta: DLQ
        }
        _, err = createWelcome.Execute(ctx, command.CreateWelcomeInput{UserID: userID}) // ctx traz a tx da inbox
        return err
    }
}
```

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
