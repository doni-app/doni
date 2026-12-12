---

status: aceita
date: 2026-12-11
---

# Dados locais ficam dentro do kind; `--reset` recria o cluster

## Contexto e problema

O ambiente local guarda dados: os bancos de cada serviço, as contas do Zitadel, os eventos do Kafka, o andamento no Temporal, o índice do Meilisearch e os logs do Grafana. É preciso decidir onde ficam e quando somem.

## Opções consideradas

- Dentro do container do kind
- Numa pasta do projeto montada no kind, com volumes de caminho fixo

## Decisão

Escolhida: **dentro do container do kind**.

```
mise run dev:stop / reiniciar o computador / tilt down   dados ✓
mise run dev --reset                                     dados ✗ (por escolha)
cluster quebrado ─▶ mise run dev --reset --seed          volta com os dados de exemplo
```

### Consequências

- Bom: sem configuração de volume por componente.
- Ruim: apagar o cluster apaga os dados. A segurança dos dados locais vem do seed ([0086](0086-seeds-pelos-rpcs.md)), e não do volume.
- Aceito: com uma pasta do projeto, um cluster recriado **não reconecta os volumes antigos sozinho**. O kind cria pastas novas, e cada volume precisaria de um caminho fixo configurado à mão.
