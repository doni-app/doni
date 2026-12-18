---

status: aceita
date: 2026-12-16
---

# Um chart Helm para todos os serviços, com as migrações num Job

## Contexto e problema

Os 12 serviços precisam dos mesmos objetos no Kubernetes: Deployment, Service, a rota no Envoy e as migrações do Atlas antes de subir ([0022](0022-sql-primeiro-e-migracoes-com-atlas.md)). Era preciso decidir como escrever esses manifests sem 12 cópias, e como as migrações chegam ao cluster.

## Opções consideradas

Manifests:

- Um chart Helm para todos, com um arquivo de valores por serviço
- Kustomize, com uma base e uma pasta por serviço
- YAML completo em cada serviço

Migrações:

- Um estágio `migrate` no Dockerfile do serviço, rodado por um Job
- As migrações num ConfigMap, com uma imagem genérica do Atlas
- Um initContainer no Deployment do serviço

## Decisão

Escolhida: **um chart Helm para todos** (`infra/charts/service`) e **um estágio `migrate` no Dockerfile, rodado por um Job**.

Cada serviço guarda só o que é dele:

```yaml
# apps/identity/deploy/values.yaml
name: identity
routes:
  - doni.identity.v1.IdentityService # Services públicos do Connect (nunca os *InternalService)
```

O chart monta:

```
Job <s>-migrate ──▶ Deployment <s> ◀── Service <s> ◀── HTTPRoute (api.doni.localhost/doni.<ctx>.v1.<X>Service/)
  atlas migrate apply                                     + SecurityPolicy (o Envoy confere o JWT)
```

O estágio `migrate` é a imagem do Atlas Community com a pasta `migrations/` do serviço. A tag da imagem fixa a versão das migrações. No ambiente local, o Tilt monta as duas imagens (dev e migrate) e só sobe o serviço depois do Job. Na nuvem, o Argo CD roda o Job antes de atualizar o serviço (hook `PreSync`).

### Consequências

- Bom: um serviço novo é um arquivo de valores. Mudar a forma de todos é mudar um chart.
- Bom: continua um Dockerfile por serviço ([0082](0082-um-dockerfile-com-estagios-dev-e-prod.md)), e o Argo CD lê o mesmo chart.
- Bom: o arquivo de valores fica dentro de `apps/<s>/`, então mexer nele marca o serviço como afetado no Nx.
- Ruim: um serviço com uma necessidade diferente precisa de uma opção nova no chart, que vale para todos.
- Atenção: o ConfigMap tem limite de 1 MB, e o initContainer migraria duas vezes com duas réplicas. Por isso as outras opções saíram.

## Mais informações

- Variáveis que o chart põe em todo serviço: `DATABASE_URL` (Secret `pg-<s>`), `AUTH_ISSUER` e `AUTH_AUDIENCE` (ConfigMap `auth`, escrito pelo OpenTofu), `OTEL_SERVICE_NAME` e `OTEL_EXPORTER_OTLP_ENDPOINT` (o coletor).
- O Envoy fala HTTP/1.1 com os serviços: o Fastify do TS não aceita HTTP/2 sem TLS, e o Connect funciona nos dois.
- **Edição (2026-12-18):** o serviço também declara os seus eventos (`events.publishes` e `events.consumes`), e o chart cria os tópicos, a publicação da outbox, o conector do Debezium e a DLQ. Um serviço sem RPC não tem rota na borda.
