# Migrações do organization com o Atlas Community (ADR 0022).
#
#   nx run organization:db:diff --name=add_x   cria migrations/<data>_add_x.sql
#   nx run organization:db:lint                avisa de mudança perigosa
#   nx run organization:db:validate            confere o atlas.sum
#
# A Community não lê o Drizzle direto (external_schema), então o target
# db:schema gera tmp/schema.sql com o `drizzle-kit export` antes.
env "local" {
  src = "file://tmp/schema.sql"
  # Banco descartável, num container, onde o Atlas calcula as diferenças.
  dev = "docker://postgres/19.0-alpine/dev?search_path=public"
  migration {
    dir = "file://migrations"
  }
}
