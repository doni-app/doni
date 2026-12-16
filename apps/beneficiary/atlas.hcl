# Migrações do beneficiary com o Atlas Community (ADR 0022).
#
#   nx run beneficiary:db:diff --name=add_x   cria migrations/<data>_add_x.sql
#   nx run beneficiary:db:lint                avisa de mudança perigosa
#   nx run beneficiary:db:validate            confere o atlas.sum
#
# O esquema desejado é o schema.sql do serviço mais a outbox do kit (ADR 0020).
# A Community só lê um arquivo, então o db:schema junta os dois em
# tmp/schema.sql (fora do git).
env "local" {
  src = "file://tmp/schema.sql"
  dev = "docker://postgres/19.0-alpine/dev?search_path=public"
  migration {
    dir = "file://migrations"
  }
}
