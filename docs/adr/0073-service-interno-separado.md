---

status: aceita
date: 2026-12-11
---

# RPCs internos num service separado: `<Contexto>InternalService`

## Contexto e problema

O app fala ConnectRPC direto com os serviços ([0007](0007-connectrpc-ate-os-apps.md)), e cada RPC vira um caminho HTTP (`/doni.identity.v1.IdentityService/GetMe`). Alguns RPCs são só para outros serviços, como o `GetUser`, que devolve dados de qualquer pessoa. Se ficarem no mesmo service do app, o app consegue chamá-los. O mTLS fica para depois do piloto, e mesmo com ele o ingress é um pod confiável: o mTLS sozinho não distingue um RPC público de um interno.

## Opções consideradas

- Dois services por contexto: `<Contexto>Service` (app e web) e `<Contexto>InternalService` (entre serviços)
- Um service só, com uma checagem de "quem chamou" em cada RPC interno

## Decisão

Escolhida: **dois services por contexto**, no mesmo pacote `doni.<contexto>.v1`. Complementa a tabela de nomes do [0053](0053-convencoes-de-nomes.md).

```proto
service IdentityService         { rpc GetMe(...) returns (...); }    // app e web
service IdentityInternalService { rpc GetUser(...) returns (...); }  // só serviços
```

A borda (Envoy Gateway) bloqueia `/*InternalService/*` por prefixo de caminho.

### Consequências

- Bom: um RPC interno novo já nasce protegido, sem ninguém lembrar de nada.
- Bom: quem revisa um PR vê pelo nome o que é público.
- Bom: vale para as quatro linguagens, porque o gRPC (Rust e Elixir) usa o mesmo formato de caminho.
- Atenção: um service interno só é criado quando tiver o primeiro RPC.

## Mais informações

- Depois do piloto, o mTLS com uma política de autorização do Linkerd soma uma segunda camada: "o `IdentityInternalService` só aceita o organization e o volunteer". A separação pelo nome deixa essa política com uma regra por service.
- No catálogo do planejamento, `identity.v1.UserService/GetUser` passa a ser `doni.identity.v1.IdentityInternalService/GetUser`.
