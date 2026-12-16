---

status: aceita
date: 2026-12-15
---

# Listas paginadas por cursor, com `page_size` e `page_token`

## Contexto e problema

Todo serviço vai ter RPCs que devolvem listas: notificações, doações, campanhas, itens do estoque. Sem uma regra comum, cada um pagina de um jeito, e o app e a web precisam tratar cada lista à parte. Era preciso decidir o formato no contrato e como o serviço acha a próxima página.

## Fatores da decisão

- O app rola listas que mudam enquanto a pessoa navega (chegam notificações novas).
- O mesmo formato em TS, Go, Rust e Elixir.
- Consultas rápidas mesmo com muitas linhas.

## Opções consideradas

- Cursor opaco (`page_size`, `page_token`, `next_page_token`), como o AIP-158 da Google
- Número da página (`page`, `per_page`), com `OFFSET` no SQL
- Sem paginação, com um limite fixo

## Decisão

Escolhida: **cursor opaco**.

```proto
message ListMyNotificationsRequest {
  // 0 = o padrão (20). No máximo 50.
  int32 page_size = 1 [(buf.validate.field).int32 = {gte: 0, lte: 50}];
  // Vazio na primeira página; depois, o next_page_token da resposta anterior.
  string page_token = 2 [(buf.validate.field).string.max_len = 512];
}

message ListMyNotificationsResponse {
  repeated Notification notifications = 1;
  // Vazio quando não há mais páginas.
  string next_page_token = 2;
}
```

O token guarda a chave de ordenação do último item da página e o id dele. A próxima página começa depois desse item:

```
página 1: ORDER BY id DESC LIMIT 21          → 20 itens + 1 a mais? então há próxima
          next_page_token = token(último id)
página 2: WHERE id < <último id> ORDER BY id DESC LIMIT 21
```

- **Tamanho:** `page_size` 0 vira 20; o máximo é 50. Acima disso, `invalid_argument` pelo protovalidate.
- **Token:** texto opaco para quem chama. Por dentro, JSON em base64url. Não é segredo: o filtro de dono (`user_id = ...`) continua no `WHERE`. Um token que não decodifica dá `invalid_argument` com `PAGE_TOKEN_INVALID`.
- **Saber se há mais:** o serviço busca um item a mais que o `page_size`. Não há contagem total.
- **Ordem:** cada RPC diz a sua no comentário do `.proto`. Com UUIDv7 ([0051](0051-ids-uuidv7.md)), ordenar pelo id já é ordenar pela criação.
- **Kits:** o kit Go tem o pacote `page` (tamanho e token). O kit TS ganha o mesmo quando houver a primeira lista em TS.

### Consequências

- Bom: um item novo no topo não faz a próxima página repetir ou pular itens, o que acontece com `OFFSET`.
- Bom: a consulta usa o índice e custa o mesmo na página 1 e na página 100.
- Ruim: não dá para pular direto para a página 7, nem mostrar "página 3 de 12". As telas do Doni rolam e não precisam disso.

## Prós e contras das opções

### Número da página

- Bom: simples, e permite pular páginas.
- Ruim: com `OFFSET`, o banco lê e descarta as linhas anteriores; fica mais lento a cada página.
- Ruim: itens novos deslocam a lista, e a página seguinte repete itens.

### Sem paginação

- Ruim: quem copia o modelo copia a falta de paginação, e a lista quebra quando cresce.

## Mais informações

- [AIP-158: Pagination](https://google.aip.dev/158).
- O primeiro uso é o `ListMyNotifications` do notification (passo 6.4).
