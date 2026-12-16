# Contas padrão do ambiente local (ADR 0087). A trava: só são criadas num
# Zitadel em *.localhost. Contra qualquer outro, o plano falha e explica.

locals {
  accounts = var.local_accounts ? {
    admin     = { email = "admin@doni.local", first = "Admin", last = "Doni" }
    doador    = { email = "doador@doni.local", first = "Doador", last = "Exemplo" }
    entidade  = { email = "entidade@doni.local", first = "Colaboradora", last = "Marcelândia" }
    entidade2 = { email = "entidade2@doni.local", first = "Colaborador", last = "Sinop" }
  } : {}
}

resource "terraform_data" "local_only" {
  count = var.local_accounts ? 1 : 0

  lifecycle {
    precondition {
      condition     = local.dev
      error_message = "As contas padrão só podem ser criadas no ambiente local (*.localhost), e este Zitadel é ${var.domain}."
    }
  }
}

resource "zitadel_human_user" "local" {
  for_each = local.accounts

  org_id                       = local.org_id
  user_name                    = each.value.email
  email                        = each.value.email
  is_email_verified            = true
  first_name                   = each.value.first
  last_name                    = each.value.last
  display_name                 = "${each.value.first} ${each.value.last}"
  preferred_language           = "pt"
  initial_password             = var.local_password
  initial_skip_password_change = true

  depends_on = [terraform_data.local_only]
}

# Os vínculos das contas de entidade vêm no M1, com o organization e o OpenFGA.
resource "zitadel_user_grant" "admin" {
  count = var.local_accounts ? 1 : 0

  org_id     = local.org_id
  project_id = zitadel_project.doni.id
  user_id    = zitadel_human_user.local["admin"].id
  role_keys  = [zitadel_project_role.admin.role_key]
}

# Usuário de máquina do seed (ADR 0086). Com o papel de cliente de login, ele
# entra como as contas locais sem navegador, e o seed chama os RPCs como elas.
resource "zitadel_machine_user" "seed" {
  count = var.local_accounts ? 1 : 0

  org_id      = local.org_id
  user_name   = "seed"
  name        = "Seed do ambiente local"
  description = "Entra como as contas locais para criar os dados de exemplo (ADR 0086)."

  depends_on = [terraform_data.local_only]
}

resource "zitadel_instance_member" "seed" {
  count = var.local_accounts ? 1 : 0

  user_id = zitadel_machine_user.seed[0].id
  roles   = ["IAM_LOGIN_CLIENT"]
}

resource "zitadel_personal_access_token" "seed" {
  count = var.local_accounts ? 1 : 0

  org_id          = local.org_id
  user_id         = zitadel_machine_user.seed[0].id
  expiration_date = "2029-01-01T00:00:00Z"
}
