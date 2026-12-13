---

status: aceita
date: 2026-12-11
---

# Pastas dentro dos serviços: `domain`, `application`, `entrypoints` e `infrastructure`

## Contexto e problema

A arquitetura dos serviços ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)) define camadas, mas não os nomes das pastas nem como cada linguagem as organiza. Go, Rust e Elixir tratam pastas como pacotes ou módulos, o que muda o jeito de ter "uma pasta por caso de uso".

## Opções consideradas

Para as pastas de fora do núcleo:

- `entrypoints/` (quem chama a aplicação) + `infrastructure/` (o que a aplicação chama)
- Só `infrastructure/`, com entrada e saída juntas
- Uma pasta por tecnologia na raiz (`connect/`, `postgres/`…)
- `adapters/<tecnologia>/`
- `adapters/inbound/` + `adapters/outbound/`
- `interface/` + `infrastructure/`

Para os casos de uso:

- Uma pasta por caso de uso no TypeScript e um arquivo por caso de uso em Go, Rust e Elixir
- Uma pasta (pacote) por caso de uso em todas as linguagens

## Decisão

Escolhidas: **`domain/`, `application/`, `entrypoints/` e `infrastructure/`**, e **uma pasta por caso de uso no TypeScript, um arquivo por caso de uso nas outras linguagens**.

```
domain/            agregados, objetos de valor, eventos e erros de domínio
application/
  ports/           interfaces (escrita e leitura)
  commands/        casos de uso que mudam o estado
  queries/         casos de uso que só leem
entrypoints/       quem CHAMA a aplicação: connect/, grpc/, temporal/, kafka/
infrastructure/    o que a aplicação CHAMA: postgres/, valkey/, clients/
```

Por linguagem:

|                     | Raiz                                                   | Caso de uso                                                                                          | Teste                                     |
| ------------------- | ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------- | ----------------------------------------- |
| TypeScript (NestJS) | `apps/<serviço>/src/`                                  | pasta `commands/publish-campaign/` com `publish-campaign.ts`                                         | `publish-campaign.test.ts` na mesma pasta |
| Go                  | `apps/<serviço>/internal/` (e `cmd/<serviço>/main.go`) | arquivo `command/accept_donation.go`; pacotes no singular (`command`, `query`, `port`, `entrypoint`) | `accept_donation_test.go` ao lado         |
| Rust                | `apps/<serviço>/src/`                                  | arquivo `commands/schedule_collection.rs`                                                            | `mod tests` no próprio arquivo            |
| Elixir (Phoenix)    | `apps/<serviço>/lib/<serviço>/`                        | arquivo `commands/send_message.ex`                                                                   | `test/…/send_message_test.exs`            |

### Consequências

- Bom: os nomes mostram a direção das dependências: `entrypoints` e `infrastructure` apontam para `application`, que aponta para `domain`.
- Bom: `domain`, `application` e `infrastructure` são os termos dos livros de DDD.
- Bom: cada linguagem segue o próprio costume, com a mesma ideia.
- Atenção: no Elixir, a pasta de entrada mantém o nome padrão do Phoenix (`lib/<serviço>_web/`), porque os geradores do Phoenix contam com ele.

## Mais informações

- No Rust, `domain` e `application` podem virar crates próprias, para o compilador impedir imports proibidos. Decidido: um crate por camada ([0106](0106-crates-por-camada-no-rust.md)).
- Nomes de arquivos e tipos: [0053](0053-convencoes-de-nomes.md).
