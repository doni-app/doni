---

status: aceita
date: 2026-12-10
---

# Segredos com External Secrets Operator e Infisical

## Contexto e problema

Senhas e chaves precisam chegar ao cluster e ao computador de cada dev sem ficarem no Git.

## Opções consideradas

- External Secrets Operator + Infisical
- SOPS + age no Git
- Sealed Secrets

## Decisão

Escolhida: **External Secrets Operator + Infisical**, na nuvem do Infisical, plano grátis: interface web, histórico e permissão por pessoa. O mesmo Infisical serve o cluster e o computador de cada dev.

### Consequências

- Bom: nada para operar, e os segredos continuam acessíveis mesmo se o cluster cair.
- Atenção: o plano grátis tem até 5 identidades (pessoas e máquinas) e 3 ambientes por projeto. Acompanhar o limite.
