# Glossário

A linguagem do Doni: a palavra que usamos na conversa e nas telas, o nome no código e o serviço que é dono do conceito. Ver o [ADR 0044](../adr/0044-glossario-e-mapa-de-contextos.md).

Regras:

- Nas telas e na documentação, usamos a coluna **Termo**. No código, a coluna **No código** ([ADR 0005](../adr/0005-idioma-do-codigo-e-da-documentacao.md)).
- Um conceito novo entra aqui no mesmo PR que o cria.
- As regras de cada conceito vêm do planejamento. Quando o código mudar uma regra, este arquivo muda junto.

## Identidade e acesso · `identity`

| Termo              | No código            | O que é                                                                                                            |
| ------------------ | -------------------- | ------------------------------------------------------------------------------------------------------------------ |
| Usuário            | `User`               | Uma pessoa com conta. A identidade é o `sub` do Zitadel ([0095](../adr/0095-id-do-usuario-e-o-sub-do-zitadel.md)). |
| Conta              | `Account`            | O cadastro do usuário no Doni (`RegisterAccount`), feito depois do cadastro no Zitadel.                            |
| Contato verificado | `ContactVerified`    | Telefone ou e-mail confirmado por código. Colaborador só entra numa equipe com telefone verificado.                |
| Doador             | `Donor` (`donor_id`) | Um usuário que oferece itens ou faz Pix. Não é um agregado próprio: é o papel do usuário numa doação.              |

## Entidades e equipe · `organization`

| Termo                   | No código                          | O que é                                                                                                                                                                                                                                                                                         |
| ----------------------- | ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Entidade                | `Organization`                     | A instituição que recebe doações (o CEFAC, o Lar Esperança). CNPJ único na plataforma. Só entidade aprovada publica pedidos e campanhas ou recebe doações. Sempre tem pelo menos um Dono. Em código é `Organization` ([ADR 0050](../adr/0050-organization-como-nome-da-entidade-no-codigo.md)). |
| Verificação da entidade | `OrganizationVerificationWorkflow` | Consulta a Receita (BrasilAPI), aplica as regras automáticas, espera a decisão do admin e lembra a cada 3 dias.                                                                                                                                                                                 |
| Colaborador, membro     | `Member`                           | Uma pessoa da equipe de uma entidade. O último Dono não pode sair nem ser removido.                                                                                                                                                                                                             |
| Dono                    | `Owner` (papel)                    | O papel máximo na entidade.                                                                                                                                                                                                                                                                     |
| Papel, permissão        | `Role`                             | Um conjunto de permissões, gravado no OpenFGA.                                                                                                                                                                                                                                                  |
| Convite                 | `Invitation`                       | Chamado para entrar na equipe. Expira em 7 dias.                                                                                                                                                                                                                                                |
| Admin da plataforma     | `PlatformAdmin`                    | Quem decide a verificação das entidades (`DecideOrganizationReview`).                                                                                                                                                                                                                           |

## Recebedores · `beneficiary`

| Termo                       | No código           | O que é                                                                                                                                            |
| --------------------------- | ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| Recebedor, família atendida | `Beneficiary`       | A família ou pessoa atendida por uma entidade. Os dados seguem a versão do modelo usada no cadastro. Sem consentimento, nunca aparece em campanha. |
| Modelo de recebedor         | `BeneficiarySchema` | Os campos do cadastro, definidos por cada entidade. Versões são imutáveis: mudar os campos cria uma versão nova.                                   |
| Referência opaca            | `BeneficiaryRef`    | O identificador que os outros serviços usam no lugar dos dados da família. Os eventos levam só ela.                                                |
| Consentimento               | `Consent`           | A autorização da família (LGPD), por exemplo para aparecer numa campanha.                                                                          |
| Atendimento                 | `ServiceVisit`      | O registro de um atendimento. A anotação é cifrada.                                                                                                |
| Registro de acesso          | `AccessLog`         | Quem viu os dados de uma família, quando e por quê.                                                                                                |
| Lista nominal               | `NominalList`       | A lista com nomes das famílias, exigida por alguns financiadores. Só sai com motivo e gera registro de acesso.                                     |
| Perfil público              | `PublicProfile`     | O que pode aparecer numa campanha (por exemplo, "Kit Idoso nº 12"), sem nome, endereço nem foto.                                                   |

## Catálogo, pedidos e estoque · `inventory`

| Termo                   | No código            | O que é                                                                                                                                                                    |
| ----------------------- | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Categoria, subcategoria | `Category`           | Agrupa os itens do catálogo (alimentos, higiene, roupas…).                                                                                                                 |
| Item do catálogo        | `CatalogItem`        | Algo que pode ser doado, com unidade fixa (kg, un, L). Só item ativo recebe doação.                                                                                        |
| Pedido                  | `Need`               | O que a entidade precisa. Um tipo só: cesta, fralda, roupa ou móvel. Um pedido para uma família guarda só a referência privada; nunca publica nome, endereço ou foto.      |
| Selo Urgente            | `urgent` (em `Need`) | Marca um pedido como urgente. Exige a data "precisa até".                                                                                                                  |
| Oferta para um pedido   | `NeedOffer`          | Um doador se oferece para atender um pedido.                                                                                                                               |
| Estoque                 | `Stock`              | O saldo de um item numa entidade. O saldo nunca fica negativo.                                                                                                             |
| Lote                    | `StockLot`           | Uma entrada no estoque com a sua origem (uma doação ou uma fonte de recurso).                                                                                              |
| Movimentação            | `StockMovement`      | Toda entrada ou saída do estoque, sempre com referência (doação, distribuição ou ajuste justificado). Só recebe inserções ([ADR 0048](../adr/0048-sem-event-sourcing.md)). |
| Triagem                 | `Sorting`            | A conferência dos itens recebidos.                                                                                                                                         |
| Descarte                | `Discard`            | Saída de itens vencidos ou estragados.                                                                                                                                     |
| Kit                     | `Kit`                | Um conjunto de itens montado a partir de uma receita. A receita tem pelo menos um item. Montar baixa do estoque os lotes mais antigos primeiro.                            |
| Receita do kit          | `KitRecipe`          | Os itens e as quantidades de um tipo de kit.                                                                                                                               |

## Doação de itens · `donation`

| Termo              | No código          | O que é                                                                                                                                                                                                                   |
| ------------------ | ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Sacola             | — (só no app)      | Os itens escolhidos pelo doador, guardados no aparelho. Nada vai ao servidor até ele confirmar. Uma sacola é de uma entidade por vez.                                                                                     |
| Doação             | `Donation`         | A oferta de itens de um doador para uma entidade. Só itens ativos do catálogo. A entidade aceita em até 48 h, ou a doação expira. Cancelamento só até a coleta começar. A quantidade aceita é menor ou igual à oferecida. |
| Item da doação     | `DonationItem`     | Um item e a sua quantidade dentro da doação.                                                                                                                                                                              |
| Processo da doação | `DonationWorkflow` | Conduz a doação: aceite em 48 h, coleta, conferência, entrada no estoque, até os itens saírem para as famílias.                                                                                                           |
| Conferência        | `ReceiptConfirmed` | A entidade confere o que chegou.                                                                                                                                                                                          |

## Distribuição · dono a confirmar

| Termo                           | No código      | O que é                                                                                                 |
| ------------------------------- | -------------- | ------------------------------------------------------------------------------------------------------- |
| Distribuição, entrega à família | `Distribution` | A entrega de itens a uma família. O comprovante é obrigatório. Os itens não passam do saldo do estoque. |

## Logística e coleta · `logistics`

| Termo                | No código        | O que é                                                                                                                 |
| -------------------- | ---------------- | ----------------------------------------------------------------------------------------------------------------------- |
| Coleta               | `Collection`     | Buscar a doação na casa do doador. Uma coleta ativa por doação. A localização só é compartilhada com a coleta iniciada. |
| Modalidade           | `CollectionMode` | Como os itens chegam: o doador leva ou alguém busca.                                                                    |
| Janela de horário    | `TimeWindow`     | O período em que a coleta pode acontecer.                                                                               |
| Entregador           | `Courier`        | Quem faz a coleta. No piloto, voluntários e a equipe da entidade.                                                       |
| Parceiro de coleta   | `PickupPartner`  | Um comércio que guarda doações para a entidade buscar (dias e janela combinados). Não precisa de conta no Doni.         |
| Rota de parceiros    | `PickupRoute`    | A rota semanal (terça e sexta) pelos parceiros do dia.                                                                  |
| Retirada no parceiro | `PartnerPickup`  | O registro do que foi buscado num parceiro.                                                                             |

## Doações em dinheiro e fontes de recurso · `payment`

| Termo                   | No código          | O que é                                                                                                                                                         |
| ----------------------- | ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Conta Pix               | `PixAccount`       | A conta da entidade no seu PSP. Uma conta ativa por entidade. As credenciais são sempre cifradas. O Doni nunca fica com o dinheiro.                             |
| Cobrança Pix            | `PixCharge`        | Um QR Code gerado para uma doação. Expira em 1 h se não for paga.                                                                                               |
| Doação em dinheiro      | `MonetaryDonation` | Um Pix confirmado. Idempotente por `txid` e `endToEndId`. O valor é confirmado no PSP, nunca pelo app.                                                          |
| Conciliação             | `Reconciliation`   | A conferência diária com o extrato do PSP.                                                                                                                      |
| Despesa, uso do recurso | `Expense`          | Como a entidade usou o dinheiro.                                                                                                                                |
| Fonte de recurso        | `FundingSource`    | Dinheiro de um financiador (por exemplo, o MPMT ou a Prefeitura), com termo e prazo de prestação. O saldo nunca fica negativo: despesa só até o valor recebido. |
| Prestação de contas     | `FunderReport`     | O relatório para o financiador.                                                                                                                                 |

## Campanhas · `campaign`

| Termo                  | No código              | O que é                                                                                                                                |
| ---------------------- | ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Campanha               | `Campaign`             | Um chamado com meta e prazo. O fim vem depois do início; a meta é maior que zero. "Adote um idoso" exige o consentimento do recebedor. |
| Meta                   | `CampaignGoal`         | O valor ou a quantidade que a campanha quer alcançar.                                                                                  |
| Contribuição vinculada | `CampaignContribution` | Uma doação ou um Pix contado na meta da campanha.                                                                                      |

## Comunicação · `communication` e `notification`

| Termo                  | No código              | O que é                                                                                         |
| ---------------------- | ---------------------- | ----------------------------------------------------------------------------------------------- |
| Conversa               | `Conversation`         | O chat de uma doação. Só os participantes da doação entram. Encerra 7 dias depois da conclusão. |
| Mensagem               | `Message`              | Uma mensagem na conversa.                                                                       |
| Transferir atendimento | `TransferConversation` | Passar a conversa para outra pessoa da equipe.                                                  |
| Notificação            | `Notification`         | Um aviso por push, e-mail ou WhatsApp.                                                          |
| Preferências           | `Preference`           | Os canais e assuntos que a pessoa quer receber.                                                 |

## Reputação e transparência · `reputation`

| Termo                  | No código           | O que é                                                                                                        |
| ---------------------- | ------------------- | -------------------------------------------------------------------------------------------------------------- |
| Avaliação              | `Review`            | A nota do doador para a entidade. Uma por doação concluída, de 1 a 5.                                          |
| Nota da entidade       | `OrganizationScore` | A média das avaliações.                                                                                        |
| Livro de transparência | `LedgerEntry`       | O registro público do que entrou e saiu, sem dados pessoais.                                                   |
| Raiz diária            | `DailyRoot`         | O resumo criptográfico do dia, publicado num repositório Git público para provar que o livro não foi alterado. |

## Voluntariado · `volunteer`

| Termo           | No código       | O que é                                                                                                          |
| --------------- | --------------- | ---------------------------------------------------------------------------------------------------------------- |
| Voluntário      | `Volunteer`     | Uma pessoa que ajuda uma entidade. Um termo aceito por entidade e versão. Menor de idade precisa de responsável. |
| Turno           | `Shift`         | Uma tarefa com data, hora e vagas. As vagas são maiores que zero.                                                |
| Inscrição       | `ShiftSignup`   | Um voluntário num turno. Só com o termo de adesão aceito.                                                        |
| Termo de adesão | `VolunteerTerm` | O termo de voluntariado da entidade.                                                                             |
| Presença        | `Attendance`    | O registro de que o voluntário compareceu. Soma as horas.                                                        |

## Nomes do planejamento que mudaram

| No planejamento                                                                 | No código                                                                          |
| ------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `entity-service`, `Entity*` (por exemplo, `EntityRegistered`, `EntityApproved`) | `organization`, `Organization*` (`OrganizationRegistered`, `OrganizationApproved`) |
| `EntityVerificationWorkflow`                                                    | `OrganizationVerificationWorkflow`                                                 |
| `EntityScore`                                                                   | `OrganizationScore`                                                                |
| tópico `doni.entity.v1`                                                         | `doni.organization.v1`                                                             |
