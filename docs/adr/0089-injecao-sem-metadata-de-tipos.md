---

status: aceita
date: 2026-12-11
---

# NestJS sem `emitDecoratorMetadata`: toda injeção por token

## Contexto e problema

O Nest costuma descobrir o que injetar lendo o tipo dos parâmetros do construtor, o que exige `emitDecoratorMetadata`. O compilador do Vitest não suporta essa opção, e os testes passariam a precisar de um plugin SWC. O [0057](0057-injecao-de-dependencia.md) já monta tudo no módulo com `useFactory`.

## Opções consideradas

- Sem metadata: toda injeção explícita por token
- Com metadata, no jeito clássico do Nest (`constructor(private repo: ProfileRepository)`)

## Decisão

Escolhida: **sem `emitDecoratorMetadata`**.

```ts
{ provide: UpdateProfile,
  useFactory: (repo, clock) => instrumented(new UpdateProfile(repo, clock)),
  inject: [PROFILE_REPOSITORY, CLOCK] }
```

### Consequências

- Bom: o Vitest roda sem plugin, e o build é o `tsc` normal.
- Bom: continua o [0057](0057-injecao-de-dependencia.md): a montagem fica toda à vista no módulo.
- Ruim: alguns exemplos da internet, que contam com a metadata, não funcionam copiados direto.
