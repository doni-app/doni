---

status: aceita
date: 2026-12-13
---

# Testes Go com `testing` e testify, e fakes escritos à mão

## Contexto e problema

Os casos de uso Go recebem portas como interfaces ([0057](0057-injecao-de-dependencia.md)). Falta decidir como escrever as checagens e como substituir as portas nos testes.

## Opções consideradas

- `testing` com testify (só `require` e `assert`)
- Só a biblioteca padrão, com `go-cmp`

## Decisão

Escolhida: **`testing` com testify, só `require` e `assert`**, sem suítes nem mocks. As portas são substituídas por **fakes escritos à mão**.

```go
func TestAcceptDonation_RejectsWhenNotPending(t *testing.T) {
    repo := fake.NewDonationRepository(donation.Accepted())
    _, err := command.AcceptDonation{Donations: repo}.Execute(ctx, in)
    require.ErrorIs(t, err, domain.ErrDonationNotPending)
}
```

### Consequências

- Bom: o mais usado em Go, com mensagens de falha claras.
- Bom: os fakes são código comum, fáceis de ler e de depurar.

## Mais informações

- Versão na decisão: testify v1.12.1. Integração com Testcontainers ([0036](0036-playwright-maestro-e-testcontainers.md)).
