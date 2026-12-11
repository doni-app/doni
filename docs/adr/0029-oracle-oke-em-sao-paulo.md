---

status: aceita
date: 2026-12-10
---

# Kubernetes de produção na Oracle (OKE), em São Paulo, com nós Arm

## Contexto e problema

O Doni roda em Kubernetes. Era preciso um provedor barato, com região no Brasil, que comporte um piloto com 1 ou 2 entidades e cresça depois.

## Opções consideradas

- Oracle OKE em São Paulo, nós Arm (Ampere A1), cluster Basic
- Vultr VKE (São Paulo sem balanceador e +50%)
- Akamai LKE (~US$ 237)
- Magalu (~R$ 927 + taxa de R$ 330)
- DigitalOcean (sem região na América do Sul)
- Google, AWS e Azure (2,5 a 4 vezes mais caros)

## Decisão

Escolhida: **Oracle OKE em São Paulo, nós Arm, cluster Basic**, com dois perfis:

- **Piloto** (1 ou 2 entidades, demonstração): 4 OCPU e 24 GB no total, 1 réplica por peça, ~US$ 30/mês usando a cota grátis.
- **Depois:** 3 nós de 8 GB, ~US$ 100 a 135/mês; Enhanced (SLA, US$ 73) quando houver uso real.

É o mais barato com região no Brasil, com preço igual no mundo todo e uma segunda região em Vinhedo.

### Consequências

- Bom: Arm é igual aos Macs com chip Apple.
- Ruim: todas as imagens precisam de versão arm64 (conferir cada uma).
- Atenção: escolher São Paulo como região principal ao criar a conta.
- Atenção: a Oracle pode recuperar instâncias grátis ociosas (CPU, rede e memória abaixo de 20% por 7 dias).
- Atenção: a cota grátis caiu em 2026 e pode mudar.
- Atenção: 3 × 8 GB fica justo com a observabilidade. Acompanhar o uso.

## Mais informações

- Saiu do planejamento a Vultr. Os arquivos ficam no Cloudflare R2 ([0026](0026-cloudflare-r2-para-arquivos.md)).
