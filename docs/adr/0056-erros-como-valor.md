---

status: aceita
date: 2026-12-11
---

# Erros esperados como valor, em todas as linguagens

## Contexto e problema

Há dois tipos de erro: o **esperado** (uma regra de negócio, como "campanha não está em rascunho") e o **inesperado** (um bug, o banco fora do ar). Go, Rust e Elixir já tratam o erro esperado como valor. No TypeScript, o costume é lançar exceção, e nada avisa quais erros um caso de uso pode lançar.

## Opções consideradas

- Erros esperados como valor também no TypeScript, com um `Result` próprio num pacote compartilhado
- Exceções no TypeScript

## Decisão

Escolhida: **erros esperados como valor nas quatro linguagens**. No TypeScript, um `Result` pequeno e próprio no `service-kit-ts` ([0061](0061-kits-compartilhados-dos-servicos.md)). Erros inesperados continuam como exceção (TS), `panic` só em último caso (Go e Rust) e processo que cai e é reiniciado pelo supervisor (Elixir).

```ts
async execute(input: PublishCampaignInput): Promise<Result<PublishCampaignOutput, CampaignNotFoundError | CampaignNotDraftError>> {
  const campaign = await this.campaigns.get(CampaignId.from(input.campaignId));
  if (!campaign) return err(new CampaignNotFoundError());
  const published = campaign.publish(this.clock.now());
  if (!published.ok) return published;
  await this.campaigns.save(campaign);
  return ok({ campaignId: campaign.id.value, status: "published" });
}
```

Um único tradutor, na entrada, converte o erro para o código do ConnectRPC/gRPC:

| Erro             | Código                | Exemplo                                                                              |
| ---------------- | --------------------- | ------------------------------------------------------------------------------------ |
| Não encontrado   | `not_found`           | `CampaignNotFoundError`                                                              |
| Regra de negócio | `failed_precondition` | `CampaignNotDraftError`                                                              |
| Entrada inválida | `invalid_argument`    | o protovalidate pega quase tudo antes ([0008](0008-protovalidate-para-validacao.md)) |
| Sem permissão    | `permission_denied`   | resposta do OpenFGA ([0019](0019-openfga-para-permissoes.md))                        |
| Inesperado       | `internal`            | sem detalhes na resposta; detalhes no log e no trace                                 |

### Consequências

- Bom: a assinatura mostra quais erros podem acontecer, e o compilador obriga a tratá-los.
- Bom: as quatro linguagens seguem o mesmo modelo.
- Ruim: no TypeScript, mais linhas (`if (!r.ok) return r`), parecido com o `if err != nil` do Go.

### Como confirmar

- Revisão de PR: nenhum `throw` para regra de negócio em `domain/` ou `application/`.
