---

status: aceita
date: 2026-12-11
---

# Facade só por dentro de um adapter, sem camada própria

## Contexto e problema

Adapter e facade são parecidos. O **adapter** faz algo de fora encaixar numa porta nossa (cada PSP de Pix tem a sua API; todos implementam `PixGateway`). A **facade** esconde vários passos atrás de um pedido simples (cadastrar uma entidade no Zitadel são 4 chamadas). Era preciso decidir onde uma facade pode aparecer.

## Opções consideradas

- Só por dentro de um adapter, quando a API de fora é complicada
- Uma camada de facades entre os entrypoints e os casos de uso
- Facades para telas

## Decisão

Escolhida: **facade só por dentro de um adapter**, sem pasta nem camada própria.

```ts
// infrastructure/zitadel/zitadel-identity.provider.ts
export class ZitadelIdentityProvider implements IdentityProvider {
	async createOrganizationWithAdmin(org: NewOrg, admin: NewAdmin) {
		const orgId = await this.zitadel.addOrganization(org.name);
		const userId = await this.zitadel.addHumanUser(orgId, admin.email);
		await this.zitadel.addOrgMember(orgId, userId, ["ORG_OWNER"]);
		await this.zitadel.sendInvitation(userId);
		return ok(orgId);
	}
}
```

### Consequências

- Bom: nenhuma camada que só repassa chamadas.
- A "fachada pública" de cada serviço é o seu `.proto` ([0006](0006-protobuf-e-buf-para-contratos.md)); os casos de uso são a fachada da aplicação.
- O que seria uma "facade para telas" já existe como endpoint de tela ([0007](0007-connectrpc-ate-os-apps.md)), que é uma consulta comum ([0047](0047-cqrs-leve-dentro-do-servico.md)).
