---

status: aceita
date: 2026-12-18
---

# Instruções para agentes de IA num `AGENTS.md` só, com skills e permissões no repositório

## Contexto e problema

O time usa Claude Code, Codex e Kiro, e quem contribui pode usar outros. Cada ferramenta lê um arquivo diferente. Sem uma fonte única, as instruções se repetem e ficam diferentes entre si.

## Opções consideradas

- Um `AGENTS.md` na raiz como fonte, e cada ferramenta aponta para ele
- Um arquivo por ferramenta
- Nenhuma instrução no repositório

## Decisão

Escolhida: **um `AGENTS.md` curto na raiz**, que serve de mapa: onde está cada coisa, os comandos, as regras que o código não mostra e quais skills existem.

| O quê         | Onde                                                | Quem lê                                                                        |
| ------------- | --------------------------------------------------- | ------------------------------------------------------------------------------ |
| Instruções    | `AGENTS.md`                                         | Codex e Kiro direto; Claude Code pelo `CLAUDE.md`, que só importa este arquivo |
| Passo a passo | `.agents/skills/<nome>/SKILL.md`                    | Codex direto; Claude Code pelo link `.claude/skills`                           |
| Permissões    | `.claude/settings.json` e `.codex/rules/doni.rules` | cada um o seu, com as mesmas regras                                            |

- O texto é em PT-BR; os nomes das skills, em inglês ([0005](0005-idioma-do-codigo-e-da-documentacao.md)).
- Um `AGENTS.md` dentro de uma pasta só entra quando houver uma armadilha que só vale ali.
- As permissões liberam o que só lê ou confere (`git diff`, `nx affected`), pedem confirmação para o que sai do computador ou apaga (`git push`, `--reset`) e barram `git push --force` e a leitura de `.env`.
- O uso de IA nas contribuições tem regras no [CONTRIBUTING](../../CONTRIBUTING.md#uso-de-ia): quem abre o PR responde pelo código e diz que usou.

### Consequências

- Bom: uma mudança vale para todas as ferramentas, e as skills servem também para pessoas.
- Atenção: as permissões existem em dois arquivos. Mudou um, mude o outro.
- Atenção: permissão evita acidente, não é segurança. Quem protege o `develop` é o GitHub ([0099](0099-ci-no-github-actions.md)).

## Mais informações

- O Kiro tem a própria pasta de skills (`.kiro/skills`). O link para ela entra depois de testar se ele segue links.
