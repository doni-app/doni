output "issuer" {
  value = "${local.dev ? "http" : "https"}://${var.domain}"
}

output "project_id" {
  value = zitadel_project.doni.id
}

output "web_client_id" {
  value = zitadel_application_oidc.web.client_id
}

output "app_client_id" {
  value = zitadel_application_oidc.app.client_id
}

output "seed_token" {
  value     = var.local_accounts ? zitadel_personal_access_token.seed[0].token : null
  sensitive = true
}
