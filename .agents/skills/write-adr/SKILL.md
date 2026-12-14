---

name: write-adr
description: Registra uma decisão técnica do Doni. Use quando alguém decidir algo novo de arquitetura, infraestrutura, contrato ou convenção, quando uma decisão mudar uma já registrada, ou quando perguntarem se algo precisa de ADR.
---

# Registrar uma decisão (ADR)

Os ADRs ficam em `docs/adr/`, no formato MADR, em PT-BR. A escolha de bibliotecas de cada linguagem **não** é ADR: fica em `docs/linguagens/<linguagem>.md`.

## 1. Decida se é ADR ou guia

Leia a seção "Quando escrever um ADR" de `docs/adr/README.md`. Em resumo, é ADR se a decisão:

- atravessa serviços ou linguagens; ou
- é difícil de desfazer; ou
- abre exceção a outro ADR.

Se nenhuma vale, edite o guia da linguagem (a tabela "Resumo" e a seção do assunto) e pare aqui.

Na dúvida, pergunte ao dev antes de escrever.

## 2. Confira se já existe

Procure no índice (`docs/adr/README.md`) e com `grep -ril "<assunto>" docs/adr`. Se a decisão muda uma existente:

- **não reescreva** o ADR aceito;
- crie um novo e marque o antigo com `status: substituída por [NNNN](NNNN-titulo.md)`;
- se é só uma exceção ou um detalhe novo, acrescente uma nota curta no antigo apontando para o novo.

## 3. Escreva

1. Próximo número: o maior `NNNN` em `docs/adr/` mais um.
2. Copie `docs/adr/template.md` para `docs/adr/NNNN-titulo-curto.md` (minúsculas, hifens, sem acento).
3. Preencha:
   - título com o problema e a escolha;
   - **Contexto** em duas ou três frases;
   - **Opções consideradas**: as que foram de fato discutidas, com a escolhida em negrito na Decisão;
   - **Consequências** com `Bom:`, `Ruim:` ou `Atenção:`;
   - **Como confirmar**, se houver checagem no CI ou na revisão.
4. Apague as seções opcionais vazias e os comentários do modelo.
5. `status: aceita` só se o dev já aprovou; senão, `proposta`. `date:` é a data de hoje.

Estilo: frases curtas, exemplos de código quando ajudam, links relativos para outros ADRs (`[0056](0056-erros-como-valor.md)`) e para os guias (`../linguagens/go.md#logs`).

## 4. Ligue ao resto

- Acrescente a linha no índice do `docs/adr/README.md`, na seção certa (número, decisão, data).
- Se a decisão afeta um ADR ou guia existente, acrescente lá uma nota curta com o link.
- Confira se nenhum link ficou quebrado nos arquivos que você mexeu.

## 5. Commit

Um commit só com o ADR e as notas: `docs: add ADR NNNN <assunto em inglês>`. Não faça push.
