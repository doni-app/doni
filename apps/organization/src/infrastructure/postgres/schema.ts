// Esquema do banco do organization em Drizzle. É a fonte do `drizzle-kit
// export`, que o Atlas usa para gerar as migrações (ADR 0022): mudou aqui,
// rode `nx run organization:db:diff --name=<o_que_mudou>` (skill add-migration).

// A tabela outbox é igual em todos os serviços (ADR 0020).
export { outbox } from "@doni/service-kit-ts/outbox";
