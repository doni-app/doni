#!/usr/bin/env bash
# Configura o Zitadel local com o OpenTofu (ADR 0087). Quem chama é o Tilt.
set -euo pipefail
cd "$(dirname "$0")/local"

# O token do usuário de máquina que o chart criou na instalação.
TF_VAR_zitadel_token=$(kubectl --context kind-doni get secret -n zitadel iam-admin-pat -o jsonpath='{.data.pat}' | base64 -d)
export TF_VAR_zitadel_token

tofu init -input=false >/dev/null
tofu apply -input=false -auto-approve
