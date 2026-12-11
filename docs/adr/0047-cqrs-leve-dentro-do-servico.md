---

status: aceita
date: 2026-12-11
---

# CQRS leve: separar comandos e consultas dentro do serviço

## Contexto e problema

As telas pedem listas e páginas que juntam vários dados (o painel de doações, a página da campanha). Montar essas respostas carregando agregados é lento e força o domínio a servir às telas.

## Opções consideradas

- Sem separação: as consultas carregam agregados e convertem
- CQRS leve: comandos pelo agregado, consultas por SQL, no mesmo banco
- CQRS completo: um banco de leitura separado em cada serviço, atualizado por eventos

## Decisão

Escolhida: **CQRS leve**, no mesmo banco do serviço.

- **Comandos** (`PublishCampaign`) passam pelo agregado, que aplica as regras, e gravam a tabela e a outbox juntas.
- **Consultas** (`GetCampaignPage`) chamam uma porta de leitura (por exemplo, `CampaignPageReader`), implementada em SQL no adaptador. Não passam pelo agregado e nunca gravam.
- **Um comando devolve só o mínimo** (o id e o novo status). A tela que precisar de mais chama uma consulta.

Como um comando lê dados:

| Situação                                      | Como                                                                                                                             |
| --------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| O agregado que vai mudar                      | `repository.get(id)`                                                                                                             |
| Regra sobre o próprio agregado                | dentro dele (por exemplo, `StockItem.deduct` confere o saldo)                                                                    |
| Regra sobre outros registros do mesmo serviço | método do repositório que devolve um valor simples (`existsByCpf`, `countActive`), com uma restrição no banco garantindo a regra |
| Dados de outro serviço                        | nunca o banco dele: cópia local por eventos ou chamada ConnectRPC ([0021](0021-postgresql-com-cloudnativepg.md))                 |

### Consequências

- Bom: leituras rápidas com SQL direto, e o domínio fica livre das necessidades das telas.
- Bom: consultas também são testadas sem banco, porque passam por uma porta ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)).
- Ruim: o SQL de leitura e o agregado leem as mesmas tabelas, então uma mudança no esquema pode afetar os dois.

### Como confirmar

- Revisão de PR: nenhuma consulta grava, e nenhum comando devolve uma tela inteira.

## Mais informações

- O CQRS completo já existe onde se paga: a busca no Meilisearch ([0024](0024-meilisearch-para-busca.md)), as cópias locais por eventos e o livro de transparência.
