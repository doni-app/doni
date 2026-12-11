---

status: aceita
date: 2026-12-11
---

# Manter um glossário e um mapa de contextos

## Contexto e problema

Cada serviço é um contexto delimitado, com banco próprio ([0021](0021-postgresql-com-cloudnativepg.md)). O código é escrito em inglês e a documentação e as telas em PT-BR ([0005](0005-idioma-do-codigo-e-da-documentacao.md)), então cada conceito tem dois nomes. E quem depende de quem entre os 12 serviços está só na cabeça de quem planejou.

## Fatores da decisão

- O Doni é aberto a contribuidores de fora, que não participaram do planejamento.
- É um projeto de aprendizagem de DDD.
- A LGPD pede saber por onde passam os dados pessoais.

## Opções consideradas

- Glossário + mapa de contextos em `docs/arquitetura/`, atualizados junto com o código
- Só o glossário
- Nada formal

## Decisão

Escolhida: **glossário + mapa de contextos em `docs/arquitetura/`**, atualizados no mesmo PR que muda o código.

- **Glossário** (linguagem ubíqua): o termo em PT-BR, o nome no código e o contexto em que vale. Exemplo: Doação ↔ `Donation` (donation); Entrada no estoque ↔ `StockReceipt` (inventory).
- **Mapa de contextos**: cada relação entre serviços e o seu tipo. Exemplos:
  - donation → inventory: **cliente e fornecedor**. O donation chama `ReceiveStock`, e o inventory define o contrato.
  - payment → campaign: o campaign escuta `doni.payment.v1` e traduz para a sua própria língua numa **camada anticorrupção**.
  - Os `.proto` são a **linguagem publicada** de cada contexto ([0006](0006-protobuf-e-buf-para-contratos.md)).

### Consequências

- Bom: a mesma palavra na conversa, na tela e no código.
- Bom: quem chega descobre qual serviço é dono de quê e quem depende de quem.
- Ruim: os dois documentos precisam ser mantidos. Sem disciplina, ficam desatualizados.

### Como confirmar

- O modelo de PR (passo 6 da fundação) pergunta: "Criou um termo novo ou uma relação nova entre serviços? Atualizou `docs/arquitetura/`?".

## Mais informações

- Os documentos são criados depois da rodada de nomes, porque dependem dela (por exemplo, o contexto das entidades se chama `organization` no código, [0050](0050-organization-como-nome-da-entidade-no-codigo.md)).
