---

status: aceita
date: 2026-12-10
---

# Um cluster PostgreSQL com CloudNativePG, um database por serviço

## Contexto e problema

Cada serviço deve ser dono dos seus dados, mas pagar 12 servidores de banco no piloto não cabe no orçamento.

## Opções consideradas

- Um cluster CloudNativePG, com um database e um usuário por serviço
- Postgres gerenciado da Vultr
- Um cluster por serviço
- Banco compartilhado

## Decisão

Escolhida: **um cluster CloudNativePG** (primário + réplica, backup no object storage), **com um database e um usuário por serviço**. Temporal e OpenFGA têm database próprio no mesmo cluster. Dá banco por serviço sem pagar 12 servidores.

### Consequências

- Bom: cada serviço só enxerga o próprio banco.
- Regra: nada de JOIN nem chave estrangeira entre serviços. Dados de outro serviço vêm por ConnectRPC, por cópia local alimentada por eventos ou por endpoint de tela.
- Bom: um serviço pesado pode ir para um cluster próprio depois.

## Mais informações

- **Edição (2026-12-16):** o ambiente local usa o PostgreSQL 19.0 (padrão do CloudNativePG 1.31), uma instância, com um database e um usuário por serviço, um para o Zitadel e um usuário `debezium` com replicação. Os serviços leem o `DATABASE_URL` do Secret `pg-<serviço>`.
