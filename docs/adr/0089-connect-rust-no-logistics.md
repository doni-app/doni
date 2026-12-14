---

status: aceita
date: 2026-12-13
---

# O logistics fala Connect, com connect-rust

## Contexto e problema

O [0015](0015-quatro-linguagens-por-etapas.md) diz que o Rust fala gRPC, porque no planejamento não havia Connect para Rust. Com gRPC, o app precisaria de um segundo transporte (gRPC-Web) só para o logistics. Hoje existe o connect-rust, na organização `connectrpc`, antes da 1.0, mas passando na suíte completa de conformidade do Connect.

## Opções consideradas

- connect-rust: Connect, gRPC e gRPC-Web
- tonic (gRPC), com `tonic-web` para o app

## Decisão

Escolhida: **connect-rust**. Substitui a parte "Rust fala gRPC" do [0015](0015-quatro-linguagens-por-etapas.md). O Elixir continua em gRPC.

```
app ──Connect──▶ todos os serviços, inclusive o logistics
```

### Consequências

- Bom: o app usa o mesmo transporte para todos os serviços.
- Bom: integra com o Axum na mesma porta, e tem interceptors (como o `WithInterceptors` do connect-go).
- Risco aceito: antes da 1.0, a API pode mudar.
- Aceito: usa o runtime buffa, e não o prost. Não tem protovalidate, o que não muda nada: o Rust já valida à mão ([0074](0074-mensagens-de-validacao-em-pt-br.md)).

### Como confirmar

- No início do M4, rever: se a API ainda estiver mudando muito, trocar para tonic com `tonic-web`, num ADR novo.

## Mais informações

- Versões conferidas em 2026-12-13; conferir de novo no início do M4, quando o código do logistics começar.
- Versão na decisão: `connectrpc` 0.9.1 (a 0.10.0 saiu em 2026-12-10).
