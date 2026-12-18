---

status: aceita
date: 2026-12-11
---

# Seeds pelos próprios RPCs, idempotentes, com datas a partir do início do comando

## Contexto e problema

O ambiente local precisa subir com dados de exemplo (entidades, campanhas, doações) para testar sem cadastrar tudo à mão.

## Opções consideradas

- Pelos próprios RPCs
- SQL direto em cada banco
- SQL direto, gravando também na outbox

## Decisão

Escolhida: **pelos próprios RPCs**. Um script chama os casos de uso na ordem certa. O seed é um recurso do Tilt e só começa quando os serviços estão prontos.

- **Idempotente:** só cria o que ainda não existe, procurando por chaves naturais (e-mail, CNPJ de exemplo). Rodar duas vezes não duplica.
- **Datas:** o seed lê um único horário, T0, quando o comando começa. Toda data futura é calculada a partir dele (prazo da campanha = T0 + 10 dias).
- **Sem passado:** tudo acontece "agora". Não existe relógio ajustável para criar histórico no passado.
- **Trava:** o seed só roda contra o cluster `kind-doni`.

### Consequências

- Bom: os eventos saem pela outbox como na vida real, então a busca, a reputação e as notificações recebem tudo.
- Bom: o seed também é um teste de fumaça. Se ele quebra, algum fluxo quebrou.
- Bom: cada serviço acrescenta a sua parte quando nasce.
- Ruim: é mais lento que SQL direto.
- Aceito: não há histórico espalhado no tempo. Se alguma tela precisar disso (por exemplo, gráficos de transparência), um relógio ajustável só no ambiente local volta a ser discutido com a tela na mão.

## Mais informações

- **Edição (2026-12-18):** o seed fica em `apps/seed`, em TypeScript, e o Node roda o `.ts` direto. Ele entra como cada conta local pelo usuário de máquina `seed` ([0087](0087-zitadel-com-opentofu-e-logins-locais.md)), com o mesmo fluxo do app (código + PKCE).
- Antes de criar qualquer coisa, espera o conector do identity ter o slot no Postgres. Um evento gravado antes disso não seria publicado ([0020](0020-outbox-com-debezium.md)).
- Hoje ele cria as contas no identity. O T0 entra com a primeira data futura.
