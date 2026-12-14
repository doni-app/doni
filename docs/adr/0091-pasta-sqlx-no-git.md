---

status: aceita
date: 2026-12-13
---

# A pasta `.sqlx/` do SQLx vai para o git

## Contexto e problema

O `sqlx::query!` confere o SQL contra o banco durante a compilação. Sem banco, usa a pasta `.sqlx/` com o resultado da última checagem. Pelo [0071](0071-codigo-gerado-dos-contratos-fora-do-git.md), o que é gerado fica fora do git.

## Opções consideradas

- `.sqlx/` no git, gerada com `cargo sqlx prepare`
- CI e Docker sobem um Postgres para compilar
- Consultas sem checagem em tempo de compilação

## Decisão

Escolhida: **`.sqlx/` no git**, como exceção ao [0071](0071-codigo-gerado-dos-contratos-fora-do-git.md). O CI confere se a pasta está atualizada.

### Consequências

- Bom: o CI e o Docker compilam sem banco.
- Bom: o SQL continua checado contra o esquema na compilação.
- Atenção: quem muda uma consulta roda `cargo sqlx prepare` antes do commit.
