# Migrações do search com o Atlas Community (ADR 0022).
#
#   nx run search:db:diff --name=add_x   cria migrations/<data>_add_x.sql
#   nx run search:db:lint                avisa de mudança perigosa
#   nx run search:db:validate            confere o atlas.sum
#
# O esquema desejado é o schema.sql do serviço mais a inbox do kit (o search consome eventos e não publica).
# A Community só lê um arquivo, então o db:schema junta os dois em
# tmp/schema.sql (fora do git).
env "local" {
  src = "file://tmp/schema.sql"
  dev = "docker://postgres/18.7-alpine/dev?search_path=public"
  migration {
    dir = "file://migrations"
  }
}
