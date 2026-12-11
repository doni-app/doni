---

status: aceita
date: 2026-12-11
---

# Licença AGPL-3.0-or-later nos serviços e apps, MIT nos pacotes compartilhados

## Contexto e problema

O repositório estava sob MIT. O Doni é um serviço que roda na internet: com MIT, qualquer um pode pegar o código, melhorar e oferecer como serviço fechado, sem devolver as melhorias. Ao mesmo tempo, os pacotes de uso geral (tokens, componentes, contratos) podem servir a outros projetos.

## Opções consideradas

- MIT em tudo (como estava)
- AGPL-3.0 nos serviços e apps, MIT nos pacotes compartilhados

## Decisão

Escolhida: **AGPL-3.0-or-later nos serviços e apps, MIT em cada pacote compartilhado**. A variante "or later" permite adotar versões futuras da licença sem pedir autorização a cada contribuidor.

### Consequências

- Bom: quem rodar uma versão modificada do Doni como serviço precisa publicar o código.
- Bom: tokens, componentes e contratos podem ser reaproveitados por qualquer projeto.
- Atenção: cada pacote compartilhado traz o próprio arquivo `LICENSE` (MIT) e o campo `license` no `package.json`.
- O Zitadel também é AGPL ([0023](0023-zitadel-para-identidade-e-login.md)).

## Mais informações

- Texto da licença: [`LICENSE`](../../LICENSE).
