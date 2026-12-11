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
- Separar os tipos, sem dados pessoais, mas com atributos que não identificam a pessoa (por exemplo, o tamanho da família)
- Dados pessoais no evento, criptografados com uma chave por pessoa (_crypto-shredding_)
- O mesmo evento dentro e fora do serviço
- Eventos magros (só ids)

## Decisão

Escolhida: **separar os dois tipos e publicar eventos completos, sem nenhum dado pessoal**.

- **Evento de domínio:** um tipo interno do serviço (em `domain/`). Pode mudar à vontade.
- **Evento de integração:** definido no `.proto`, publicado no tópico do contexto ([0009](0009-formato-dos-eventos.md)). Só alguns eventos de domínio viram de integração, por um tradutor no adaptador.
- **Conteúdo:** o que os outros serviços precisam para reagir, sem chamar de volta. Por exemplo, `{ donation_id, organization_id, items: [{ sku, qty }], accepted_at }`.
- **Dados pessoais:** nunca. A regra vale para **pessoa física** (doador, voluntário, família, responsável por uma entidade): nada de nome, CPF, telefone, e-mail, endereço ou foto, só ids. Quem precisar do dado pessoal pede ao serviço dono, que confere a permissão ([0019](0019-openfga-para-permissoes.md)) e registra o acesso.
- **Dados de instituição** (pessoa jurídica) não são dados pessoais e podem ir no evento: razão social, CNPJ, endereço da sede, telefone institucional.

```
OrganizationRegistered { organization_id, legal_name, cnpj, city, address, categories }   ✅
BeneficiaryRegistered  { beneficiary_id, organization_id, registered_at }                  ✅
DonationAccepted       { donation_id, donor_id, organization_id, items, accepted_at }      ✅
DonationAccepted       { …, donor_name: "Marina", donor_phone: "…" }                       ❌
```

### Consequências

- Bom: refatorar o domínio não quebra os consumidores.
- Bom: menos chamadas entre serviços.
- Bom: apagar um dado pessoal a pedido é apagar no serviço dono, não em eventos espalhados.
- Bom: o controle de acesso, o log de acesso e a criptografia por campo continuam valendo, porque o dado pessoal não sai do serviço dono.
- Ruim: quem precisa de um dado pessoal (por exemplo, o notification, para enviar uma mensagem) faz uma chamada a mais e depende do serviço dono estar no ar.
- Atenção: numa cidade pequena, um conjunto de atributos sem nome (bairro + composição da família) pode identificar uma pessoa. Por isso não entram nem esses atributos.

### Como confirmar

- Revisão de todo `.proto` de evento de integração: nenhum campo de dado pessoal de pessoa física.

## Mais informações

- **Quando rever:** se o inventory precisar de números da família (por exemplo, tamanho e necessidades) para planejar o estoque, avaliar no marco do beneficiary (M2) incluir atributos que não identificam, com cada atributo justificado.
- A criptografia com uma chave por pessoa foi descartada: cada consumidor precisaria acessar as chaves, complexo demais para o piloto.
