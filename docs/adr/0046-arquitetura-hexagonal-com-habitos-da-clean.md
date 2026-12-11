---

status: aceita
date: 2026-12-11
---

# Arquitetura dos serviços: hexagonal, com os hábitos da Clean que padronizam

## Contexto e problema

As decisões anteriores definem como os serviços conversam entre si. Faltava decidir como cada serviço se organiza por dentro. O mesmo caso de uso pode ser chamado por várias entradas (ConnectRPC, activity do Temporal, consumidor do Kafka) e usa várias saídas (Postgres, outbox, outros serviços).

## Fatores da decisão

- Testar as regras sem banco e sem framework.
- Todos os serviços com a mesma cara, nas quatro linguagens.
- Pouca cerimônia para 3 devs e 12 serviços.

## Opções consideradas

- Camadas (controller → service → repository)
- Hexagonal (portas e adaptadores)
- Clean Architecture completa
- Fatias verticais (uma pasta por caso de uso com tudo dentro)
- Hexagonal com alguns hábitos da Clean

## Decisão

Escolhida: **hexagonal, com quatro hábitos da Clean**. A estrutura (domínio no centro, portas e adaptadores) vem do hexagonal. Da Clean vem o que padroniza:

1. **Uma pasta por caso de uso**, sempre com o mesmo formato, separada em `commands/` e `queries/`.
2. **`Input` e `Output` próprios** em cada caso de uso. O caso de uso não recebe nem devolve tipos gerados do `.proto`; o adaptador traduz.
3. **Uma interface comum** a todos os casos de uso (`execute(input) → output`), num pacote compartilhado. Rastreio, log e métricas embrulham todos os casos de uso num lugar só.
4. **A regra de dependência conferida no CI.**

Ficam de fora da Clean: presenter e porta de saída por caso de uso, uma interface para cada caso de uso, e os nomes dos anéis (`entities`, `interface-adapters`, `frameworks`). No Doni toda saída é um proto do ConnectRPC, então o presenter só repassaria dados.

Esqueleto (os detalhes por linguagem estão em [0052](0052-pastas-dentro-dos-servicos.md)):

```
src/
├── domain/          agregados, objetos de valor, eventos e erros de domínio
├── application/
│   ├── ports/       interfaces de que a aplicação precisa (escrita e leitura)
│   ├── commands/    um caso de uso por pasta: Input + Output + caso de uso + teste
│   └── queries/     idem, para as consultas
├── entrypoints/     ConnectRPC, Temporal, Kafka: chamam os casos de uso
├── infrastructure/  Postgres, outbox, outros serviços: implementam as portas
└── main             monta tudo
```

Regra de dependência: `entrypoints` e `infrastructure` dependem de `application`, que depende de `domain`. Nunca o contrário. O domínio não importa nada de fora dele. A aplicação não importa framework, driver de banco nem os tipos gerados do `.proto`.

Exemplo de caso de uso:

```ts
export type PublishCampaignInput = { campaignId: string; requestedBy: string };
export type PublishCampaignOutput = { campaignId: string; status: "published" };

export class PublishCampaign
	implements UseCase<PublishCampaignInput, PublishCampaignOutput>
{
	constructor(
		private readonly campaigns: CampaignRepository,
		private readonly clock: Clock,
	) {}

	async execute(input: PublishCampaignInput): Promise<PublishCampaignOutput> {
		const campaign = await this.campaigns.get(
			CampaignId.from(input.campaignId),
		);
		campaign.publish(this.clock.now());
		await this.campaigns.save(campaign);
		return { campaignId: campaign.id.value, status: "published" };
	}
}
```

Os serviços simples ([0045](0045-ddd-tatico-onde-ha-regra.md)) usam o mesmo esqueleto, com o `domain/` vazio ou quase.

### Consequências

- Bom: o caso de uso é testado com adaptadores falsos, sem Postgres.
- Bom: uma mudança no contrato fica no adaptador.
- Bom: quem abre um serviço desconhecido acha o que ele faz na lista de `commands/` e `queries/`.
- Ruim: o mapeamento proto ⇄ `Input`/`Output` precisa ser escrito em cada adaptador.

### Como confirmar

- **TypeScript:** a regra `noRestrictedImports` do Biome, configurada por pasta, barra em `domain/` e `application/` imports de framework, banco e tipos gerados.
- **Go:** o `depguard` do golangci-lint faz o mesmo por pacote.

## Prós e contras das opções

### Camadas

- Bom: simples e conhecida.
- Ruim: as regras tendem a vazar para o banco e para o framework.

### Hexagonal pura

- Bom: domínio isolado e várias entradas para o mesmo caso de uso.
- Ruim: sem um formato fixo de caso de uso, cada serviço se organiza de um jeito.

### Clean completa

- Bom: formato muito padronizado.
- Ruim: cerca de 5 arquivos por caso de uso, mais o presenter, que no Doni só repassaria dados.

### Fatias verticais

- Bom: pouca cerimônia.
- Ruim: regras se repetem entre as fatias.
