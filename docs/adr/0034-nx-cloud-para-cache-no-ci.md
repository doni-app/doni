---

status: aceita
date: 2026-12-10
---

# Cache remoto do Nx com Nx Cloud

## Contexto e problema

O CI e os devs repetem as mesmas tarefas (build, testes, lint). Um cache remoto evita refazer o que alguém já fez, mas um cache mal protegido pode ser adulterado.

## Opções consideradas

- Nx Cloud, plano Hobby
- Cache próprio no R2 (bucket)
- Só o cache do GitHub Actions

## Decisão

Escolhida: **Nx Cloud, plano Hobby** (grátis, até US$ 30 de uso por mês). Pedir o plano para open source. É a única opção segura que também acelera o computador dos devs.

### Consequências

- Bom: os runners do GitHub são grátis no repositório público.
- Ficou de fora o cache em bucket pela falha CREEP (CVE-2025-36852): quem abre um PR pode gravar um resultado adulterado. Os plugins oficiais foram descontinuados em 21/05/2026.

## Mais informações

- Será ligado no passo 7, junto com o CI ([0099](0099-ci-no-github-actions.md)). Só o `develop` grava no cache; os PRs apenas leem:
  - A chave de leitura e escrita é um segredo do ambiente `develop` do GitHub, que só aceita essa branch.
  - Sem chave (PR, fork e quem não fez `nx login`), vale o acesso padrão do workspace no Nx Cloud, que deve ficar em `read-only`.
- Os pipelines continuam no GitHub Actions. O Nx Cloud só guarda o cache.
- **Quando rever:** se o limite incomodar, voltar para o cache do GitHub Actions.
