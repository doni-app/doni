# Migrações do notification com o Atlas Community (ADR 0022).
# O esquema desejado é o schema.sql do serviço mais a inbox do kit. A Community
# só lê um arquivo, então o `nx run notification:db:schema` junta os dois em
# tmp/schema.sql (fora do git), como o drizzle-kit export do TS.
env "local" {
  src = "file://tmp/schema.sql"
  dev = "docker://postgres/19.0-alpine/dev?search_path=public"
  migration {
    dir = "file://migrations"
  }
}
