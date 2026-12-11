---

status: aceita
date: 2026-12-11
---

# Serviço de domínio só para regras que envolvem mais de um agregado

## Contexto e problema

Algumas regras envolvem mais de um agregado e não pertencem a nenhum deles. Sem um lugar definido, elas vão parar no caso de uso, misturadas com a coordenação, ou em serviços de domínio que esvaziam os agregados.

## Opções consideradas

- Serviço de domínio só nesse caso: função ou classe sem estado, em `domain/`, que não acessa o banco
- Serviços de domínio à vontade

## Decisão

Escolhida: **serviço de domínio só quando a regra é sobre mais de uma coisa por igual**. É uma função (ou classe sem estado) em `domain/`, que recebe os dados prontos e não acessa banco nem rede.

Exemplo no donation: só se oferece doação a uma entidade verificada, que aceite as categorias dos itens.

```go
// internal/domain/donation/eligibility.go
func CheckEligibility(items []Item, org OrganizationProfile) error {
	if !org.Verified {
		return ErrOrganizationNotVerified
	}
	for _, item := range items {
		if !org.Accepts(item.Category()) {
			return ErrCategoryNotAccepted
		}
	}
	return nil
}
```

Os papéis:

| Quem               | Faz                                                  |
| ------------------ | ---------------------------------------------------- |
| Caso de uso        | busca os dados (repositório, cópia local) e coordena |
| Serviço de domínio | decide sobre mais de uma coisa, sem acessar o banco  |
| Agregado           | decide sobre si mesmo                                |

### Consequências

- Bom: a regra é testada como função pura, sem banco nem objetos falsos.
- Atenção: se a regra é quase toda sobre um agregado, ela vira um método dele, recebendo o resto como parâmetro (`d.Accept(by, org)`).
