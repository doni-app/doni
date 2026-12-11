---

status: aceita
date: 2026-12-10
---

# Testes de TypeScript com Vitest 5, e Jest só no app

## Contexto e problema

Web, serviços NestJS, pacotes e app precisam de um executor de testes.

## Opções consideradas

- Vitest 5 na web, no NestJS e nos pacotes; Jest com o preset do Expo só no app
- Jest em tudo
- Executor nativo do Node

## Decisão

Escolhida: **Vitest 5** na web, no NestJS e nos pacotes; **Jest com o preset do Expo** só no app. Go usa `go test` e Rust usa `cargo test`.

### Consequências

- Bom: rápido e o mesmo que o Storybook usa para testar componentes ([0014](0014-storybook-para-documentar-componentes.md)).
- Ruim: o app React Native ainda depende do Jest, então são dois executores.
