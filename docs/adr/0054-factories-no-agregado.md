---

status: aceita
date: 2026-12-11
---

# Agregados nascem e voltam do banco por métodos de fábrica

## Contexto e problema

Um agregado é montado em duas situações diferentes: quando **nasce** (as regras precisam ser conferidas e um evento é gerado) e quando **volta do banco** (não há o que conferir e nenhum evento deve ser gerado). Com um construtor público, dá para criar um agregado inválido ou disparar eventos de novo ao carregá-lo.

## Opções consideradas

- Dois métodos de fábrica no próprio agregado, com o construtor privado
- Uma classe de fábrica separada (`CampaignFactory`)
- Construtor público

## Decisão

Escolhida: **dois métodos de fábrica no agregado, com o construtor privado**:

- **criar** (`create`/`New`): confere as regras, gera o id ([0051](0051-ids-uuidv7.md)) e registra o evento de domínio;
- **reidratar** (`rehydrate`/`Rehydrate`): monta o objeto a partir do que está no banco, sem regras e sem eventos. Só o repositório usa.

```ts
export class Campaign {
	private constructor(/* campos */) {}

	static create(
		input: NewCampaign,
		now: Date,
	): Result<Campaign, CampaignError> {
		if (input.endsAt <= now) return err(new CampaignEndsInThePastError());
		const campaign = new Campaign(
			CampaignId.new(),
			input.organizationId,
			"draft" /* … */,
		);
		campaign.record(new CampaignCreated(campaign.id));
		return ok(campaign);
	}

	static rehydrate(snapshot: CampaignSnapshot): Campaign {
		return new Campaign(/* … */);
	}
}
```

|            | Criar                                         | Reidratar                        |
| ---------- | --------------------------------------------- | -------------------------------- |
| TypeScript | `Campaign.create(...)`                        | `Campaign.rehydrate(...)`        |
| Go         | `donation.New(...)`                           | `donation.Rehydrate(...)`        |
| Rust       | `Collection::schedule(...)` (nome do negócio) | `Collection::from_snapshot(...)` |
| Elixir     | `Conversation.start(...)`                     | `Conversation.from_schema(...)`  |

### Consequências

- Bom: não existe agregado inválido em memória.
- Bom: carregar do banco nunca dispara eventos.
- Atenção: uma classe de fábrica separada só entra quando criar exige consultar outras coisas (e então o caso de uso busca os dados antes).
