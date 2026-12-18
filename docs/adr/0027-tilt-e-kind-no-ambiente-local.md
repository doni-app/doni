---

status: aceita
date: 2026-12-10
---

# Ambiente local com Tilt e kind, por perfis

## Contexto e problema

Cada dev precisa rodar os serviços e a infraestrutura (Kafka, Postgres, Temporal…) no computador, o mais parecido possível com a produção.

## Opções consideradas

- Tilt + kind, por perfis
- Docker Compose + serviços nativos
- Ambiente na nuvem (Codespaces)

## Decisão

Escolhida: **Tilt + kind, por perfis**: um Kubernetes local com os mesmos operadores da produção; cada perfil liga só o que a tarefa precisa.

### Consequências

- Bom: fica igual à produção e os manifests são testados todo dia.
- Bom: o Tilt recarrega o código ao salvar.
- Ruim: com tudo ligado pede uns 16 GB de RAM (estimativa; a medida está no [0084](0084-ambiente-local-com-tasks-do-mise.md)). Os perfis evitam isso.
