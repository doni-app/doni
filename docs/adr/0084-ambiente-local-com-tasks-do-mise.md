---

status: aceita
date: 2026-12-11
---

# Ambiente local com tasks do mise, por perfis, num terminal só

## Contexto e problema

O ambiente local usa Tilt e kind, por perfis ([0027](0027-tilt-e-kind-no-ambiente-local.md)). Faltava decidir o comando para subir tudo, quais perfis existem e como a web e o app entram.

## Opções consideradas

- Tasks do mise
- `pnpm dev` com um script TypeScript
- Makefile ou `just`

## Decisão

Escolhida: **tasks do mise**. As flags ficam declaradas no arquivo da task, e o mise gera o `--help` e o autocompletar. A task só monta os argumentos e chama o Tilt. A ordem de subida fica no `Tiltfile`.

```bash
mise run dev                          # perfil padrão, mantém os dados
mise run dev --seed                   # sobe e cria os dados de exemplo que faltam
mise run dev --profile doacao         # liga só o que a doação precisa
mise run dev --only identity,campaign # só esses serviços (+ a infra deles)
mise run dev --reset --seed           # apaga o cluster e começa do zero
mise run dev --web --app              # sobe também a web e o app
mise run dev:stop                     # pausa tudo
mise run dev:app                      # opcional: Expo à parte, com os atalhos de teclado
mise run seed                         # roda o seed com tudo já de pé
```

Perfis:

| Perfil          | Liga                                                             |
| --------------- | ---------------------------------------------------------------- |
| `infra`         | Postgres, Kafka e Debezium, Zitadel, Envoy Gateway, Grafana LGTM |
| `base` (padrão) | `infra` + identity + organization + notification                 |
| `doacao`        | `base` + inventory, donation, payment, Temporal                  |
| `tudo`          | todos os serviços                                                |

Cada peça de infraestrutura entra no marco do seu primeiro uso, com um teste: OpenFGA no M1 (no perfil `infra`), Temporal e Meilisearch no M3, Valkey quando um serviço precisar. A tabela cresce a cada marco.

A web e o app rodam fora do cluster, no computador, como recursos locais do Tilt (`local_resource`). Tudo aparece num terminal só, com os logs separados na tela do Tilt.

### Consequências

- Bom: um comando para subir tudo, e um terminal só.
- Bom: o mise garante as versões de `kind`, `tilt`, `kubectl` e `helm`.
- Atenção: o Docker (ou Podman) é a única coisa que cada dev instala à mão.
- Aceito: tasks do mise são menos conhecidas que `pnpm dev` ou `make`. Num projeto de aprendizagem, a familiaridade não pesou.

## Mais informações

- **Edição (2026-12-16), passo 6.6:**
  - Endereços: `http://auth.doni.localhost` (Zitadel), `http://api.doni.localhost` (serviços) e `http://grafana.doni.localhost`, na porta 80 do computador (só para ele, `127.0.0.1`). O navegador trata `*.localhost` como seguro, então as passkeys funcionam sem TLS. Dentro do cluster, o CoreDNS aponta `*.doni.localhost` para o Envoy.
  - Atenção: o curl e o Envoy tratam `*.localhost` como a própria máquina e não perguntam ao DNS. O Envoy busca as chaves do Zitadel direto no Service dele; para testar de dentro de um pod, use `wget`.
  - As imagens vão para um registro local (`localhost:5001`, container `doni-registry`), fora do cluster: sobrevive ao `--reset`.
  - `mise run dev:stop` para o container do kind. O `tilt down` não apaga o que tem dados (anotação `tilt.dev/down-policy: keep`).
  - As flags `--web` e `--app` entram quando a web e o app existirem.
- **Edição (2026-12-18), passo 6.7:**
  - O notification entrou no perfil `base`, para o caminho dos eventos rodar sempre inteiro.
  - `mise run dev --reset --seed` no perfil `base` leva 4 min 16 s e usa 5,7 GiB de RAM, com as imagens do Docker já em cache.
  - Sem `--seed`, o recurso `seed` fica parado na tela do Tilt e roda com um clique.
  - `mise run token <email>` imprime o token de uma conta local. Como usar: skill `run-local-env`.
  - O perfil `tudo` (11 serviços) usa 6,9 GiB de RAM, medidos com tudo pronto e sem tráfego. Os serviços ainda são quase só o esqueleto, e faltam o Temporal e o Meilisearch: medir de novo quando entrarem.
  - No `tudo`, o limite é o disco: o cluster ocupa 16 GB (eram 22 GB antes da base comum do Go, [0082](0082-um-dockerfile-com-estagios-dev-e-prod.md)), fora o registro, as imagens e o cache do Docker. O registro guarda também as versões antigas e cresce com o uso.

- Antes da medição, a estimativa com tudo ligado era de uns 16 GB de RAM ([0027](0027-tilt-e-kind-no-ambiente-local.md)).
