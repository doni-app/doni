---

status: aceita
date: 2026-12-11
---

# `buf lint` STANDARD e `buf breaking` WIRE_JSON

## Contexto e problema

O `buf lint` confere os nomes e o estilo dos `.proto`. O `buf breaking` impede mudanças que quebram quem usa o contrato ([0006](0006-protobuf-e-buf-para-contratos.md)). Os dois têm níveis.

## Opções consideradas

- breaking `WIRE_JSON`: protege o formato binário e o JSON
- breaking `FILE`: protege também o código gerado (mover uma mensagem de arquivo quebra)

## Decisão

Escolhida: **lint `STANDARD` e breaking `WIRE_JSON`**.

### Consequências

- Bom: o `STANDARD` já cobra os nomes do [0053](0053-convencoes-de-nomes.md) (sufixo `Service`, Request e Response próprios por RPC).
- Bom: o `WIRE_JSON` protege o que importa: versões antigas do app no celular das pessoas e a web, que fala JSON.
- Aceito: reorganizar arquivos `.proto` dentro do monorepo é livre, porque todo o código gerado muda junto.

### Como confirmar

- CI: `buf lint`, `buf format --diff` e `buf breaking` contra o `develop`.
