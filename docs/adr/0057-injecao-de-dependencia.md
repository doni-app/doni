---

status: aceita
date: 2026-12-11
---

# Injeção de dependência só na borda; casos de uso são classes comuns

## Contexto e problema

Os casos de uso recebem as portas de que precisam (repositórios, relógio, clientes). Algo precisa montar essas peças. A camada `application` não pode depender de framework ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)).

## Opções consideradas

- NestJS liga tudo só no módulo; Go, Rust e Elixir ligam à mão no `main`
- `@Injectable()` nos casos de uso
- Bibliotecas de injeção em Go (`wire`, `fx`)

## Decisão

Escolhida: **a ligação fica só na borda**. No NestJS, o módulo (`*.module.ts`) é o único lugar que conhece o framework e monta os casos de uso com `useFactory`. Em Go, Rust e Elixir, a ligação é manual no `main` (ou na árvore de supervisão, no Elixir).

```ts
// campaign.module.ts
providers: [
  { provide: CAMPAIGN_REPOSITORY, useClass: PostgresCampaignRepository },
  { provide: CLOCK, useClass: SystemClock },
  {
    provide: PublishCampaign,
    useFactory: (repo, clock) => instrumented(new PublishCampaign(repo, clock)),
    inject: [CAMPAIGN_REPOSITORY, CLOCK],
  },
],
```

```go
// cmd/donation/main.go
repo := postgres.NewDonationRepository(pool)
accept := command.AcceptDonation{Donations: repo}
```

### Consequências

- Bom: os casos de uso são testados com `new`, sem subir o NestJS.
- Bom: toda a montagem de um serviço fica num lugar só.
- Ruim: no NestJS, mais linhas no módulo do que com `@Injectable()`.
