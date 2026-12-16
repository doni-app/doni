# Configuração do Zitadel do Doni (ADR 0087): o projeto, os papéis e os apps.
# Vale para o ambiente local e para a nuvem; as contas padrão só no local.

data "zitadel_orgs" "doni" {
  name        = var.org_name
  name_method = "TEXT_QUERY_METHOD_EQUALS"
}

locals {
  org_id = one(data.zitadel_orgs.doni.ids)
  dev    = endswith(var.domain, ".localhost")
}

# O id do projeto é o AUTH_AUDIENCE dos serviços (ADR 0083).
resource "zitadel_project" "doni" {
  org_id                 = local.org_id
  name                   = "Doni"
  project_role_assertion = true
}

resource "zitadel_project_role" "admin" {
  org_id       = local.org_id
  project_id   = zitadel_project.doni.id
  role_key     = "admin"
  display_name = "Admin da plataforma"
}

# Web (Next.js) e app (Expo) usam o fluxo com PKCE, sem segredo de cliente.
# O access token sai em JWT, para os serviços conferirem sem chamar o Zitadel.
resource "zitadel_application_oidc" "web" {
  org_id                      = local.org_id
  project_id                  = zitadel_project.doni.id
  name                        = "web"
  app_type                    = "OIDC_APP_TYPE_WEB"
  auth_method_type            = "OIDC_AUTH_METHOD_TYPE_NONE"
  response_types              = ["OIDC_RESPONSE_TYPE_CODE"]
  grant_types                 = ["OIDC_GRANT_TYPE_AUTHORIZATION_CODE", "OIDC_GRANT_TYPE_REFRESH_TOKEN"]
  redirect_uris               = var.web_redirect_uris
  post_logout_redirect_uris   = var.web_redirect_uris
  access_token_type           = "OIDC_TOKEN_TYPE_JWT"
  access_token_role_assertion = true
  dev_mode                    = local.dev
}

resource "zitadel_application_oidc" "app" {
  org_id                      = local.org_id
  project_id                  = zitadel_project.doni.id
  name                        = "app"
  app_type                    = "OIDC_APP_TYPE_NATIVE"
  auth_method_type            = "OIDC_AUTH_METHOD_TYPE_NONE"
  response_types              = ["OIDC_RESPONSE_TYPE_CODE"]
  grant_types                 = ["OIDC_GRANT_TYPE_AUTHORIZATION_CODE", "OIDC_GRANT_TYPE_REFRESH_TOKEN"]
  redirect_uris               = var.app_redirect_uris
  post_logout_redirect_uris   = var.app_redirect_uris
  access_token_type           = "OIDC_TOKEN_TYPE_JWT"
  access_token_role_assertion = true
  dev_mode                    = local.dev
}
