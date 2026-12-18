---

status: aceita
date: 2026-12-10
---

# Atualizar dependências com Renovate

## Contexto e problema

O monorepo tem dependências de npm, Go, Cargo, Hex, Docker, Helm, OpenTofu e GitHub Actions. Atualizar à mão não escala.

## Opções consideradas

- Renovate
- Dependabot
- Manual

## Decisão

Escolhida: **Renovate**, porque cobre npm, Go, Cargo, Hex, Docker, Helm, OpenTofu e as Actions, agrupa atualizações, espera alguns dias antes de adotar versão nova e pode aprovar sozinho as pequenas. É grátis.

### Consequências

- Bom: as versões exatas do `package.json` e a versão do pnpm no `mise.toml` e no `packageManager` sobem juntas.
- A espera antes de adotar versão nova combina com a do pnpm ([0003](0003-pnpm-12-e-node-26.md)).

## Mais informações

- A configuração está no `renovate.json`: uma vez por semana, com 3 dias de espera e sem merge automático no começo.
- Versão nova grande (major), React e Kafka só viram PR a pedido, no painel que o Renovate mantém numa issue.
- A versão dos charts do Helm fica nos `Tiltfile`. O comentário `# renovate:` acima dela é o que o Renovate lê: não apague.
