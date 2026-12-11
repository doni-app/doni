---

status: aceita
date: 2026-12-11
---

# Organizar o monorepo em `apps/` e `libs/`

## Contexto e problema

O monorepo terá 2 apps (web e mobile), 12 serviços e pacotes compartilhados (tokens, componentes, contratos). Era preciso decidir as pastas de primeiro nível.

## Opções consideradas

- `apps/` (apps e serviços) + `libs/` (código compartilhado), o padrão do Nx
- `apps/` + `services/` + `packages/`

## Decisão

Escolhida: **`apps/` + `libs/`**, porque os geradores do Nx (`nx g @nx/next:app web`) já colocam tudo no lugar certo, sem opções extras.

### Consequências

- Bom: segue a documentação e os geradores do Nx.
- Ruim: apps e serviços ficam juntos numa pasta com cerca de 14 itens.
- Para separar uns dos outros, cada projeto recebe uma etiqueta do Nx (`type:app`, `type:service`, `type:lib`). Com elas, dá para rodar comandos só nos serviços e proibir, por exemplo, que um app importe código de dentro de um serviço.
