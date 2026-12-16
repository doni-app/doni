---

status: aceita
date: 2026-12-11
---

# Esqueletos de todos os serviços antes de distribuir as issues

## Contexto e problema

As issues vão ser divididas entre os devs. Para ninguém decidir framework, estilo ou estrutura sozinho, cada serviço precisa existir com as decisões tomadas antes disso. Pelo [0015](0015-quatro-linguagens-por-etapas.md), Rust e Elixir só entram no M4 e no M7.

## Opções consideradas

- Esqueletos agora, nas pastas `apps/` deste monorepo, ou um repositório por serviço
- As quatro linguagens com código agora, ou as quatro decididas agora e só TS e Go com código
- Esqueleto só com ferramentas; com um caso de uso modelo por linguagem; ou com caso de uso em todos

## Decisão

Escolhida:

- **Pastas em `apps/<serviço>`** neste monorepo ([0001](0001-recomecar-no-mesmo-repositorio.md), [0043](0043-pastas-apps-e-libs.md)).
- **As decisões das quatro linguagens são tomadas agora (ADRs). O código nasce agora só para TS e Go**. Rust e Elixir ganham o esqueleto no M4 e no M7, seguindo o que já ficou decidido.
- **Cada esqueleto tem:** as pastas do [0052](0052-pastas-dentro-dos-servicos.md), o projeto Nx, lint e format da linguagem, health check, um teste que roda, Dockerfile, configuração por variáveis de ambiente, logs e OTel.
- **Um caso de uso modelo completo por linguagem**, para copiar:
  - TS, no identity: `RegisterAccount` e `UpdateProfile` (comandos) e `GetMe` (consulta), do RPC à outbox, com teste de integração. O `RegisterAccount` publica o `UserRegistered`: o app o chama depois do primeiro login, quando o `GetMe` responde "não encontrado", e o seed também. O webhook de eventos do Zitadel fica para o M1.
  - Go, no notification: consome `UserRegistered` e cria uma notificação de boas-vindas pendente. Mostra o consumidor (inbox, tentativas e DLQ), o envelope CloudEvents, o sqlc e o teste com Kafka de verdade.

### Consequências

- Bom: qualquer issue pode ir para qualquer dev, com o modelo para seguir.
- Bom: o CI já nasce sabendo rodar TS e Go.
- Atenção: o plano da fundação ganha um passo. O passo 6 vira "esqueleto dos serviços", e docs da comunidade, CI e push passam para o passo 7.

## Mais informações

- **Edição (2026-12-15):** o modelo Go também tem um RPC, `ListMyNotifications`, para mostrar a consulta, o handler Connect e o teste sem rede. É a primeira lista paginada ([0096](0096-paginacao-por-cursor.md)). O `Notification` é um agregado ([0045](0045-ddd-tatico-onde-ha-regra.md)).
