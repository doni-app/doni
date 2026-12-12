---

status: aceita
date: 2026-12-11
---

# Código gerado dos contratos fica fora do git

## Contexto e problema

O `buf generate` cria código TS e Go a partir dos `.proto`. Em Go, o costume é versionar o código gerado. Nos tokens, o gerado ficou fora do git ([0065](0065-arquivos-gerados-fora-do-git.md)).

## Opções consideradas

- Fora do git: o Nx gera, com cache
- Dentro do git, com o CI conferindo se está atualizado

## Decisão

Escolhida: **fora do git**, a mesma regra dos tokens. Os `.proto` são a única fonte de verdade.

### Consequências

- Bom: ninguém edita o gerado por engano, e o diff de um PR mostra só o `.proto`.
- Bom: o target `generate` do Nx tem cache e só roda quando um `.proto` muda.
- Ruim: depois de clonar, é preciso gerar antes de abrir o código no editor (`nx run-many -t generate`).
- Aceito: ninguém de fora do monorepo consegue dar `go get` no módulo dos contratos. Ele é só interno.

## Mais informações

- Saída em `libs/contracts/gen/` (no `.gitignore`). Os targets `build`, `typecheck` e `test` dependem de `generate`.
