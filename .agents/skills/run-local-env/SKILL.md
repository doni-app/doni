---

name: run-local-env
description: Sobe, pausa, recria e inspeciona o ambiente local do Doni (kind + Tilt), cria os dados de exemplo e pega o token de uma conta local para chamar a API sem navegador. Use quando precisar rodar um serviço de verdade, conferir uma mudança no cluster, chamar um RPC autenticado, seguir um evento no Kafka, ver um rastro, ou quando o ambiente local não subir.
---

# Rodar e conferir no ambiente local

Tudo roda num cluster kind (`kind-doni`), pelo Tilt (ADRs 0027 e 0084). Rode da raiz do repositório, com o Docker ligado, depois de `mise install` e `pnpm install`.

## 1. Subir

```bash
mise run dev                       # perfil base: infra + identity, organization e notification
mise run dev --seed                # e cria os dados de exemplo
mise run dev --profile infra       # infra | base | doacao | tudo
mise run dev --only identity,notification
mise run dev:stop                  # pausa; os dados ficam (feche o Tilt antes)
```

- O `mise run dev` fica preso no terminal. Um agente roda em segundo plano e espera pelo recurso, em vez de esperar um tempo fixo:

  ```bash
  tilt wait --for=condition=Ready uiresource/identity --timeout=10m
  ```

- `--reset` apaga o cluster **e os dados locais** (ADR 0085). Só use se a pessoa pedir.
- Antes do perfil `tudo`, olhe o disco (`df -h /`). Só o cluster ocupa uns 16 GB, fora o registro e o Docker. Os serviços Go dividem uma imagem base; cada serviço TS leva a própria cópia das dependências (uns 1,2 GB).

## 2. Dados de exemplo

`mise run seed` cria uma conta no Doni para cada conta local, pelos RPCs (ADR 0086). Rodar de novo não duplica. Um serviço novo acrescenta a sua parte em `apps/seed/src/<serviço>.ts`, chamada pelo `main.ts`.

## 3. Chamar a API com um token

```bash
TOKEN=$(mise run token doador@doni.local)
curl -X POST http://api.doni.localhost/doni.identity.v1.IdentityService/GetMe \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}'
```

Contas: `admin@`, `doador@`, `entidade@` e `entidade2@doni.local`. O token é igual ao que o app recebe no login e vale 12 horas.

**Limites:**

- Só funciona no ambiente local: o contexto é fixo em `kind-doni`, e o comando recusa um Zitadel fora de `*.localhost`. Não adapte para outro ambiente.
- Não grave o token em arquivo do repositório, em commit nem em issue. Peça outro quando precisar.

## 4. Conferir

Use sempre `kubectl --context kind-doni`.

| Para ver               | Comando                                                                                                                                                           |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Logs de um serviço     | `kubectl --context kind-doni logs -n doni deploy/<serviço>`                                                                                                       |
| O banco de um serviço  | `kubectl --context kind-doni exec -n postgres doni-pg-1 -c postgres -- psql -U postgres -d <serviço> -c '<sql>'`                                                  |
| Fila de quem consome   | `kubectl --context kind-doni exec -n kafka doni-dual-role-0 -- /opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server localhost:9092 --describe --all-groups` |
| Rastro (id do trace)   | `kubectl --context kind-doni exec -n observability deploy/lgtm -- curl -s http://localhost:3200/api/traces/<id>`, ou `http://grafana.doni.localhost`              |
| Conectores do Debezium | `kubectl --context kind-doni get kafkaconnector -n kafka`                                                                                                         |

Eventos de um tópico (`doni.<contexto>.v1`) ou de uma DLQ (`doni.dlq.<serviço>`, com o motivo no header `doni_dlq_error`):

```bash
kubectl --context kind-doni exec -n kafka doni-dual-role-0 -- /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 --topic doni.identity.v1 --from-beginning --timeout-ms 10000 \
  --formatter-property print.headers=true --formatter-property print.value=false
```

Ao conferir um evento, procure o `ce_id` que está na outbox. O tópico guarda mensagens antigas, e uma delas pode parecer a nova.

## 5. Quando algo falha

- **Pod com `OOMKilled`:** a compilação passou do limite de memória. No Go, confira se o estágio `dev` parte da base `doni-go-dev` (`infra/go-dev/Dockerfile`) e compila o serviço, para levar o cache do build (ADR 0082).
- **Evento na outbox que não chega ao Kafka:** olhe o conector e o slot (`select slot_name, active, wal_status from pg_replication_slots`). Com `wal_status = lost`, siga os passos do ADR 0020.
- **De dentro de um Pod, `*.doni.localhost` falha no curl:** o curl trata `*.localhost` como a própria máquina. Use `wget`.
- **Porta 80 ocupada:** o gateway usa `127.0.0.1:80`.
