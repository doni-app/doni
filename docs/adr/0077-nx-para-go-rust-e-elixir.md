---

status: aceita
date: 2026-12-11
---

# Nx com o plugin `@nx-go/nx-go` no Go e targets simples no Rust e no Elixir

## Contexto e problema

O Nx precisa saber que, por exemplo, o `donation` depende do `service-kit-go`. Só assim o `nx affected` testa o donation quando o kit muda.

## Opções consideradas

- Plugin no Go; targets simples (`nx:run-commands`) no Rust e no Elixir
- Targets simples nas três linguagens, com as dependências do Go declaradas à mão
- Um plugin para cada linguagem

## Decisão

Escolhida: **`@nx-go/nx-go` no Go e targets simples no Rust e no Elixir**.

### Consequências

- Bom: no Go, com 6 serviços e um kit, o Nx monta o grafo lendo os imports, sem lista mantida à mão.
- Bom: o `@nx-go/nx-go` acompanha a versão do Nx (24.0.0 para o Nx 24).
- Atenção: no Rust e no Elixir as dependências ficam em `implicitDependencies`. Há um serviço de cada.

## Mais informações

- Sem plugin para o Rust porque o `@monodon/rust` está parado e depende de uma versão alpha. Para o Elixir não existe plugin mantido.
