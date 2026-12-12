---

status: aceita
date: 2026-12-11
---

# Os serviços também validam o JWT

## Contexto e problema

O Envoy Gateway, na borda, valida o JWT emitido pelo Zitadel ([0023](0023-zitadel-para-identidade-e-login.md)). Faltava decidir se o serviço confia no Envoy ou confere de novo. Sem mTLS (só depois do piloto), qualquer pod do cluster consegue chamar um serviço.

## Opções consideradas

- O serviço valida o JWT de novo, com a chave pública do Zitadel em cache
- O serviço confia num cabeçalho (`x-user-id`) posto pelo Envoy

## Decisão

Escolhida: **o serviço também valida o JWT**. A validação fica no kit de cada linguagem ([0061](0061-kits-compartilhados-dos-servicos.md)). No TS, com `jose`.

### Consequências

- Bom: para se passar por outra pessoa, é preciso a chave do Zitadel, não só acesso à rede do cluster.
- Bom: custa microssegundos, porque a chave pública (JWKS) fica em cache.
- Atenção: o Envoy continua validando na borda, para recusar cedo o que é inválido.
