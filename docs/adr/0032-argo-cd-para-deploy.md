---

status: aceita
date: 2026-12-10
---

# Deploy com Argo CD (GitOps)

## Contexto e problema

As versões dos serviços precisam chegar ao cluster de forma segura e rastreável.

## Opções consideradas

- Argo CD (GitOps)
- Flux
- CI aplicando direto com `helm upgrade`

## Decisão

Escolhida: **Argo CD**: o cluster puxa do Git o estado desejado e se corrige sozinho.

### Consequências

- Bom: o CI não precisa de credencial de admin do cluster.
- Bom: o painel web mostra cada serviço, versão e saúde, bom para aprender e para demonstrar.
- Ruim: usa de 500 MB a 1 GB de RAM.
