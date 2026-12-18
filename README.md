# Doni

Plataforma de doações de código aberto para Marcelândia e Sinop (MT). O Doni liga doadores a entidades verificadas pelo CNPJ: itens, Pix, coleta, estoque, entrega às famílias e prestação de contas pública.

> **Em reconstrução.** O projeto recomeçou do zero em dezembro de 2026 e ainda não tem versão para usar. O código anterior está guardado na tag [`legado-v0`](https://github.com/doni-app/doni/tree/legado-v0).

## Como é feito

Um monorepo [Nx](https://nx.dev) com um serviço por contexto, cada um com o próprio banco. Os serviços conversam por RPC (ConnectRPC) e por eventos (Kafka).

| Parte          | Onde                       | Feito com                                        |
| -------------- | -------------------------- | ------------------------------------------------ |
| Serviços       | `apps/`                    | TypeScript (NestJS) e Go; depois, Rust e Elixir  |
| Contratos      | `libs/contracts`           | Protobuf e Buf                                   |
| Design system  | `libs/tokens`, `libs/ui-*` | React, React Native e Storybook                  |
| Ambiente local | `infra/`                   | kind, Tilt, PostgreSQL, Kafka, Zitadel e Grafana |

Os serviços prontos para servir de modelo são o `identity` (TypeScript) e o `notification` (Go). Os outros ainda são esqueletos.

## Rodar no seu computador

Você precisa de Linux ou macOS (até agora só testamos no Linux), [Docker](https://docs.docker.com/get-docker/) e [mise](https://mise.jdx.dev/getting-started.html). O mise instala o resto nas versões certas.

```bash
git clone https://github.com/doni-app/doni.git && cd doni
mise trust && mise install
pnpm install
mise run dev --seed
```

A primeira vez baixa as imagens e demora mais. Reserve uns 6 GB de RAM e 20 GB de disco. Depois de pronto:

- <http://localhost:10350>: a tela do Tilt, com o estado e os logs de cada serviço;
- <http://auth.doni.localhost>: o login (`doador@doni.local`, senha `Doni@1234`, que só vale no seu computador);
- <http://grafana.doni.localhost>: logs, rastros e métricas.

Para mexer só no código, sem subir o ambiente, os três primeiros comandos bastam.

## Para saber mais

- [Como contribuir](CONTRIBUTING.md)
- [Decisões técnicas](docs/adr/README.md): o que foi escolhido e por quê
- [Glossário](docs/arquitetura/glossario.md) e [mapa de contextos](docs/arquitetura/mapa-de-contextos.md)
- Guias de [TypeScript](docs/linguagens/typescript.md) e [Go](docs/linguagens/go.md)
- [Relatar uma falha de segurança](SECURITY.md)

## Licença

- **Serviços e apps:** [GNU Affero General Public License, versão 3 ou posterior](LICENSE) (`AGPL-3.0-or-later`).
- **Pacotes compartilhados** (`libs/`: tokens, componentes, contratos e kits): MIT. Cada pacote traz o próprio arquivo `LICENSE`.
