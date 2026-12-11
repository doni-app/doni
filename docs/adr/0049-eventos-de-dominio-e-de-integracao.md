---

status: aceita
date: 2026-12-11
---

# Separar eventos de domínio e de integração; eventos completos, sem dados pessoais

## Contexto e problema

Há dois tipos de evento: o de domínio, que o agregado usa para avisar o caso de uso dentro do serviço, e o de integração, que vai para o Kafka e vira um contrato do qual outros serviços dependem. Também era preciso decidir o que vai dentro de um evento publicado.

## Fatores da decisão

- Mudar o código interno não pode quebrar quem escuta.
- Quem escuta não deve precisar ligar de volta para entender o evento.
- O Kafka guarda eventos por dias ou para sempre, e o que entra lá não pode ser apagado a pedido da pessoa (LGPD).

## Opções consideradas

- Separar os tipos e publicar eventos completos, sem dados pessoais
- O mesmo evento dentro e fora do serviço
- Eventos magros (só ids)

## Decisão

Escolhida: **separar os dois tipos e publicar eventos completos, sem nenhum dado pessoal**.

- **Evento de domínio:** um tipo interno do serviço (em `domain/`). Pode mudar à vontade.
- **Evento de integração:** definido no `.proto`, publicado no tópico do contexto ([0009](0009-formato-dos-eventos.md)). Só alguns eventos de domínio viram de integração, por um tradutor no adaptador.
- **Conteúdo:** o que os outros serviços precisam para reagir, sem chamar de volta. Por exemplo, `{ donation_id, organization_id, items: [{ sku, qty }], accepted_at }`.
- **Dados pessoais:** nunca. Nada de nome, CPF, telefone, endereço ou foto de qualquer pessoa, só ids. Quem precisar do dado pessoal pede ao serviço dono, que controla o acesso e registra o log.

### Consequências

- Bom: refatorar o domínio não quebra os consumidores.
- Bom: menos chamadas entre serviços.
- Bom: apagar um dado pessoal a pedido é apagar no serviço dono, não em eventos espalhados.
- Ruim: quem precisa de um dado pessoal (por exemplo, o notification, para enviar uma mensagem) faz uma chamada a mais.

### Como confirmar

- Revisão de todo `.proto` de evento de integração: nenhum campo de dado pessoal.
