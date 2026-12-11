---

status: aceita
date: 2026-12-10
---

# Usar pnpm 12 e Node 26 LTS

## Contexto e problema

O monorepo precisa de um gerenciador de pacotes com workspaces e de uma versão de Node que sirva ao Next.js, ao Expo e aos serviços em TypeScript.

## Opções consideradas

- pnpm 12 + Node 26 LTS
- Bun
- npm workspaces

## Decisão

Escolhida: **pnpm 12 + Node 26 LTS**, porque os workspaces são estáveis e funcionam bem com Expo e Next.

### Consequências

- Bom: um lockfile só para o monorepo inteiro.
- Bom: o pnpm bloqueia por padrão os scripts de instalação das dependências.

## Mais informações

Detalhes definidos na montagem da base (11/12/2026):

- **Versões fixadas pelo mise** ([0042](0042-mise-para-versoes-das-ferramentas.md)): Node 26.15.0 e pnpm 12.28.0. A 12.29.0 tinha menos de 3 dias na época.
- **Espera de 3 dias** (`minimumReleaseAge: 4320` no `pnpm-workspace.yaml`): o pnpm só instala versões publicadas há pelo menos 3 dias. Pacotes adulterados costumam ser descobertos nesse prazo. Uma correção urgente pode entrar como exceção (`minimumReleaseAgeExclude`).
- **Scripts de instalação** (`allowBuilds`): cada pacote que quer rodar script na instalação precisa estar na lista. O `lefthook` está liberado (liga os hooks do git); o `nx` está bloqueado (só baixaria o cliente do Nx Cloud).
- **Versões exatas** nas `devDependencies` (`"nx": "24.1.1"`, sem `^`). Quem atualiza é o Renovate ([0037](0037-renovate-para-dependencias.md)).
- **TypeScript 6.0.3**: o Nx 24 aceita só `^5.8 || ^6.0`. O TypeScript 7 entra quando o Nx o suportar.
