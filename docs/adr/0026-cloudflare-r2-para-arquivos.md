---

status: aceita
date: 2026-12-10
---

# Usar Cloudflare R2 para arquivos e fotos

## Contexto e problema

O Doni guarda fotos, recibos, documentos e os backups do Postgres. Era preciso um armazenamento barato, compatível com S3 e que sobreviva a um problema no cluster.

## Opções consideradas

- Cloudflare R2 (API do S3) + imgproxy
- Object Storage da Vultr (US$ 18/mês fixo)
- S3 dentro do cluster (Garage, SeaweedFS)

## Decisão

Escolhida: **Cloudflare R2**: fotos, recibos e documentos, com envio direto do app por link assinado. O **imgproxy** gera miniaturas e tira a localização das fotos. Os backups do Postgres também vão para o R2.

### Consequências

- Bom: no primeiro ano (menos de 50 GB) custa menos de US$ 1/mês, e o download é sempre grátis.
- Bom: backups fora do cluster sobrevivem a um problema nele.
- Atenção: antes de guardar documentos, confirmar a região dos dados (LGPD).

## Mais informações

- **Quando rever:** perto de 1 TB ou se for preciso manter os dados no Brasil.
