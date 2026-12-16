---

status: aceita
date: 2026-12-10
---

# Observabilidade com OpenTelemetry e Grafana LGTM no cluster

## Contexto e problema

Logs, métricas e rastros dos serviços precisam ser coletados e consultados sem um custo mensal alto e sem mandar dados pessoais para terceiros.

## Opções consideradas

- OpenTelemetry + Grafana LGTM no cluster, dados no R2
- Grafana Cloud (~US$ 150/mês com 30 mil séries; o plano grátis só tem 10 mil)
- SigNoz

## Decisão

Escolhida: **OpenTelemetry + Grafana LGTM no cluster**, com os dados no R2. Leve no piloto (versões de binário único, retenção de 7 dias). Um monitor externo grátis avisa se o site cair.

### Consequências

- Bom: um Kubernetes padrão já gera ~40 mil séries. No cluster, o custo é RAM e US$ 1 a 3 de R2, sem cortar informação.
- Bom: os dados pessoais ficam com a gente.
- Ruim: usa memória do cluster ([0029](0029-oracle-oke-em-sao-paulo.md)).

## Mais informações

- **Edição (2026-12-16):** no ambiente local, o backend é a imagem `grafana/otel-lgtm` (Grafana, Loki, Tempo e Prometheus numa imagem só, 7 dias de dados), atrás de um OTel Collector por nó. O coletor recebe OTLP dos serviços e lê os logs JSON da saída padrão dos pods, ligando cada log ao rastro pelo `trace_id`. Os serviços sempre falam com o coletor; o que fica atrás dele na nuvem é decidido no teste da nuvem.
