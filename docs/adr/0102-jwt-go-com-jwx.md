---

status: aceita
date: 2026-12-13
---

# Validação do JWT no Go com `lestrrat-go/jwx`

## Contexto e problema

Os serviços também validam o JWT ([0083](0083-servicos-validam-o-jwt.md)), com a chave pública do Zitadel em cache. O Zitadel troca a chave de tempos em tempos.

## Opções consideradas

- `lestrrat-go/jwx`
- `go-jose`

## Decisão

Escolhida: **`lestrrat-go/jwx`**. Ele já traz um cache das chaves (JWKS) que se atualiza sozinho.

### Consequências

- Bom: a troca de chave do Zitadel não derruba nada e não exige código próprio.
- Aceito: o `go-jose` é mais básico, e o cache seria escrito à mão.

## Mais informações

- Versão na decisão: v3.5.1. A validação fica no `service-kit-go`.
