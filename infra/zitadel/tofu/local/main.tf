# Zitadel do ambiente local. Quem roda é o Tilt (recurso zitadel-config),
# depois que o Zitadel sobe: tofu init && tofu apply.
#
# O estado fica num Secret dentro do kind (ADR 0085): some junto com o
# `mise run dev --reset`, como o próprio Zitadel.

terraform {
  required_version = ">= 1.13"

  backend "kubernetes" {
    config_path    = "~/.kube/config"
    config_context = "kind-doni"
    namespace      = "zitadel"
    secret_suffix  = "zitadel-config"
  }

  required_providers {
    zitadel = {
      source  = "zitadel/zitadel"
      version = "3.8.8"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "3.6.0"
    }
  }
}

variable "zitadel_token" {
  description = "Token (PAT) do iam-admin, do Secret zitadel/iam-admin-pat."
  type        = string
  sensitive   = true
}

provider "zitadel" {
  domain       = "auth.doni.localhost"
  port         = "80"
  insecure     = true
  access_token = var.zitadel_token
}

provider "kubernetes" {
  config_path    = "~/.kube/config"
  config_context = "kind-doni"
}

module "zitadel" {
  source = "../module"

  domain            = "auth.doni.localhost"
  web_redirect_uris = ["http://localhost:3000/auth/callback"]
  app_redirect_uris = ["doni://auth/callback"]
  local_accounts    = true
}

# O que os serviços leem (ADR 0080, 0083): envFrom no chart dos serviços.
resource "kubernetes_config_map_v1" "auth" {
  metadata {
    name      = "auth"
    namespace = "doni"
  }
  data = {
    AUTH_ISSUER   = module.zitadel.issuer
    AUTH_AUDIENCE = module.zitadel.project_id
  }
}

# O que a web e o app vão ler quando chegarem.
resource "kubernetes_config_map_v1" "zitadel_apps" {
  metadata {
    name      = "zitadel-apps"
    namespace = "doni"
  }
  data = {
    WEB_CLIENT_ID = module.zitadel.web_client_id
    APP_CLIENT_ID = module.zitadel.app_client_id
  }
}

# O token do seed (ADR 0086), lido pelo `mise run seed`.
resource "kubernetes_secret_v1" "seed" {
  metadata {
    name      = "zitadel-seed"
    namespace = "doni"
  }
  data = {
    ZITADEL_SEED_TOKEN = module.zitadel.seed_token
  }
}

output "project_id" {
  value = module.zitadel.project_id
}
