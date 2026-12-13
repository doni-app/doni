---

status: aceita
date: 2026-12-13
---

# Serviços Go com `net/http` da biblioteca padrão

## Contexto e problema

Os serviços Go atendem ConnectRPC ([0007](0007-connectrpc-ate-os-apps.md)), o health ([0079](0079-health-check-http.md)) e o gRPC que o Rust e o Elixir falam. O gRPC exige HTTP/2.

## Opções consideradas

- Só `net/http`
- Um roteador (chi, echo)

## Decisão

Escolhida: **só `net/http`**. Desde o Go 1.22 o `ServeMux` entende método e caminho. Desde o 1.24, `http.Protocols` liga HTTP/2 sem TLS, sem pacote extra.

```go
mux := http.NewServeMux()
mux.Handle(identityv1connect.NewIdentityServiceHandler(h, connect.WithInterceptors(validate.NewInterceptor())))
mux.HandleFunc("GET /livez", health.Live)
srv := &http.Server{Addr: ":8080", Handler: mux, Protocols: protocols} // HTTP/1.1 + HTTP/2 sem TLS
```

### Consequências

- Bom: nenhuma dependência para roteamento. O Connect já roteia os RPCs.
- Bom: o mesmo servidor atende Connect, gRPC e gRPC-Web.

## Mais informações

- Versões na decisão: `connectrpc.com/connect` v1.21.1, `connectrpc.com/validate` v0.9.0, `connectrpc.com/otelconnect` v0.12.0.
