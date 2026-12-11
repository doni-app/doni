---

status: aceita
date: 2026-12-10
---

# Usar OpenTofu para infraestrutura como código

## Contexto e problema

O cluster, a rede e os demais recursos da nuvem devem ser descritos em arquivos versionados.

## Opções consideradas

- OpenTofu
- Terraform

## Decisão

Escolhida: **OpenTofu**, que usa os mesmos arquivos e provedores do Terraform (inclusive o da Oracle), com licença aberta, mantido pela Linux Foundation.

### Consequências

- Bom: o material e os provedores do Terraform servem.
- O Terraform mudou para a licença BSL em 2023.
