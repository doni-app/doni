# Como contribuir

Obrigado pelo interesse no Doni! Este guia mostra o caminho de uma contribuição. Quem participa segue o [código de conduta](CODE_OF_CONDUCT.md).

## Antes de escrever código

- **Achou um erro ou tem uma ideia?** Abra uma [issue](https://github.com/doni-app/doni/issues/new/choose). Falha de segurança é por outro caminho: [SECURITY.md](SECURITY.md).
- **Quer pegar uma issue?** Comente nela antes de começar, para ninguém fazer o mesmo trabalho. As marcadas com `good first issue` são boas para começar.
- **Mudança grande** (biblioteca, contrato, arquitetura)? Combine na issue primeiro. As decisões já tomadas estão nos [ADRs](docs/adr/README.md).

## Preparar o computador

Siga o [README](README.md#rodar-no-seu-computador). Os hooks do git são instalados no `pnpm install`: eles formatam o que você vai commitar e conferem a mensagem.

## Fazer a mudança

1. Faça um fork e crie uma branch a partir do `develop`.
2. Escreva o código e os testes. O modelo é o `apps/identity` (TypeScript) ou o `apps/notification` (Go). Há um passo a passo para cada tarefa comum em [`.agents/skills`](.agents/skills), que serve para pessoas e para agentes de IA.
3. Confira o que você mudou, com o Docker ligado:

   ```bash
   pnpm exec nx affected -t lint typecheck test build
   ```

4. Abra o PR para o `develop`, com um assunto só.

O código, os commits e os contratos são em **inglês**; a documentação e as telas, em **PT-BR** ([ADR 0005](docs/adr/0005-idioma-do-codigo-e-da-documentacao.md)).

## Título do PR e commits

O PR entra no `develop` como um commit só, e o título do PR vira a mensagem. Por isso ele segue o [Conventional Commits](https://www.conventionalcommits.org/pt-br), com o projeto como escopo:

```
feat(identity): add the account avatar
fix(notification): keep the order of the list
docs: explain how to run the tests
```

## O que acontece depois

O CI roda os testes do que mudou. Com ele verde, uma pessoa do time revisa. O PR precisa de uma aprovação para entrar.

## Uso de IA

Pode usar IA para contribuir. As regras:

- **Você responde pelo código.** Leia, entenda e teste tudo antes de abrir o PR. Se não sabe explicar uma parte, ela ainda não está pronta.
- **Diga no PR que usou**, qual ferramenta e para quê. O modelo do PR tem um campo para isso.
- **Nada de PR ou issue gerados em massa**, nem resposta de revisão colada da IA sem ler. Eles serão fechados.
- **`good first issue` é para aprender.** Faça sem IA escrevendo o código por você; tirar dúvidas com ela pode.

O [`AGENTS.md`](AGENTS.md) traz as instruções do projeto para Claude Code, Codex, Kiro e outros.

## Licença da sua contribuição

Ao contribuir, você concorda que o seu código sai com a licença da pasta: AGPL-3.0-or-later em `apps/` e no resto do repositório, MIT nos pacotes de `libs/` ([ADR 0041](docs/adr/0041-licenca-agpl-e-mit.md)). O código continua sendo seu.
