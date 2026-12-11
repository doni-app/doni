---

status: aceita
date: 2026-12-11
---

# No código, a entidade se chama `organization`

## Contexto e problema

No planejamento, a instituição que recebe as doações (o CEFAC, o Lar Esperança) se chama "entidade", e o serviço se chamava `entity`. Em código, `entity` colide com a "entidade" do DDD ([0045](0045-ddd-tatico-onde-ha-regra.md)) e com a dos ORMs: `Entity`, `entityRepository` e `entity_id` ficam ambíguos.

## Opções consideradas

- `organization`
- Manter `entity`
- `institution` ou `charity`

## Decisão

Escolhida: **`organization`** em todo o código: `Organization`, `organization_id`, `doni.organization.v1`, `OrganizationService`, `OrganizationVerificationWorkflow`. **Nas telas e na documentação, continua "entidade".**

### Consequências

- Bom: nenhuma ambiguidade com os termos do DDD e dos ORMs.
- Bom: é o mesmo nome que o Zitadel usa, e cada entidade será uma organization lá ([0023](0023-zitadel-para-identidade-e-login.md)).
- Atenção: a palavra da tela ("entidade") e a do código (`organization`) são diferentes. O glossário registra a ligação ([0044](0044-glossario-e-mapa-de-contextos.md)).

## Mais informações

- `institution` foi descartado por ser longo; `charity` sugere uma qualificação jurídica que nem toda entidade tem.
