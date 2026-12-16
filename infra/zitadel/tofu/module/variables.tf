variable "org_name" {
  description = "Organização do Zitadel onde ficam o projeto e as contas (criada na instalação)."
  type        = string
  default     = "Doni"
}

variable "domain" {
  description = "Domínio externo do Zitadel, o mesmo do emissor dos tokens."
  type        = string
}

variable "web_redirect_uris" {
  description = "Endereços de retorno do login da web."
  type        = list(string)
}

variable "app_redirect_uris" {
  description = "Endereços de retorno do login do app."
  type        = list(string)
}

variable "local_accounts" {
  description = "Cria as contas padrão do ADR 0087. Só no ambiente local."
  type        = bool
  default     = false
}

variable "local_password" {
  description = "Senha das contas locais (ADR 0087)."
  type        = string
  default     = "Doni@1234"
  sensitive   = true
}
