---

status: aceita
date: 2026-12-11
---

# Usar DDD tático só nos serviços com regras de negócio

## Contexto e problema

O DDD tático (agregados, entidades, objetos de valor, eventos de domínio e repositórios) protege regras de negócio, mas custa código e tempo. Alguns serviços têm muitas regras (a doação, o estoque); outros só recebem algo e repassam (as notificações).

## Fatores da decisão

- Equipe de 3 devs para 12 serviços.
- Aprender DDD onde ele faz diferença.

## Opções consideradas

- DDD tático completo nos 12 serviços
- DDD tático só onde há regra; script de transação nos simples
- Script de transação em todos

## Decisão

Escolhida: **DDD tático só onde há regra de verdade**. Nos serviços simples, o caso de uso faz o trabalho direto pelas portas (script de transação).

Divisão inicial, revista quando cada serviço começar no seu marco:

| Com DDD tático                                                                             | Script de transação                                                                        |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| donation, inventory, beneficiary, organization (verificação), campaign, payment, logistics | notification, reputation, identity (o Zitadel faz o trabalho pesado), communication, busca |

As peças, com exemplos:

| Peça              | Exemplo                                                                             |
| ----------------- | ----------------------------------------------------------------------------------- |
| Agregado          | `Donation` com os seus itens. Regra: doação cancelada não pode ser aceita           |
| Entidade          | a doação DON-8P3R-22, que mantém a identidade ao mudar                              |
| Objeto de valor   | `Quantity(10, "L")`, `Cnpj`, `Money(900)`: imutáveis, iguais quando o valor é igual |
| Evento de domínio | `DonationAccepted` ([0049](0049-eventos-de-dominio-e-de-integracao.md))             |
| Repositório       | um por agregado: `donations.get(id)`, `donations.save(donation)`                    |

### Consequências

- Bom: a complexidade fica onde se paga.
- Ruim: convivem dois estilos. O esqueleto igual em todos os serviços ([0046](0046-arquitetura-hexagonal-com-habitos-da-clean.md)) reduz a diferença.
- Um serviço simples que ganhar regras passa a ter o seu `domain/`.

### Como confirmar

- Revisão de PR: uma regra de negócio num serviço com DDD tático mora no agregado ou num objeto de valor, não no caso de uso.

## Mais informações

- **Revisão (2026-12-15), nos esqueletos do passo 6 ([0076](0076-esqueletos-dos-servicos-antes-das-issues.md)):** o **identity** e o **notification** passam para o lado do DDD tático.
  - identity: o agregado `Account` guarda a regra do nome de exibição e não publica evento quando nada muda.
  - notification: o agregado `Notification` nasce pendente e depois é enviado ou falha; essa troca de estado é uma regra. Ele também é o modelo Go de agregado e repositório para os serviços Go com DDD (donation, inventory, beneficiary e payment).
