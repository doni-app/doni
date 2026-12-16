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
- **Edição (2026-12-16):** a cota grátis de Arm caiu para 1.500 horas de OCPU e 9.000 GB-hora por mês, o que a Oracle diz equivaler a **2 OCPU e 12 GB** ([Free Tier](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm)). O perfil piloto de 4 OCPU e 24 GB passa da cota, e a estimativa de ~US$ 30/mês será refeita no primeiro teste na nuvem. Continuam grátis: 200 GB de disco (o disco de boot de cada nó conta), um load balancer flexível de 10 Mbps e um network load balancer.
- **Primeiro teste na nuvem:** quando houver alguns serviços rodando e pelo menos um APK. Ele usa o Free Trial da Oracle (US$ 300 por 30 dias; sem upgrade, o cartão não é cobrado e o que foi pago com o crédito é recolhido no fim), sobe tudo com `tofu apply` e apaga com `tofu destroy`. A conta é criada só na véspera, porque os 30 dias contam do cadastro. Por isso o M0 fecha sem o cluster na Oracle e sem o Argo CD ([0032](0032-argo-cd-para-deploy.md)).
