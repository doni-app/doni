---

status: aceita
date: 2026-12-11
---

# Conferência da configuração no TS com Zod

## Contexto e problema

A configuração vem de variáveis de ambiente e é conferida na partida ([0080](0080-configuracao-por-variaveis-de-ambiente.md)).

## Opções consideradas

- Zod 4
- Valibot
- Escrita à mão no kit

## Decisão

Escolhida: **Zod 4**, só para a configuração. Os contratos continuam com protovalidate ([0008](0008-protovalidate-para-validacao.md)).

```ts
export const config = z
	.object({
		PORT: z.coerce.number().default(8080),
		DATABASE_URL: z.url(),
		KAFKA_BROKERS: z.string(),
	})
	.parse(process.env);
```

### Consequências

- Bom: o mais usado, com mais exemplos e mensagens de erro claras.

## Mais informações

- Versão na decisão: 4.6.7.
