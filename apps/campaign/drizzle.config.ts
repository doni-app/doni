// Só para o `drizzle-kit export`, que gera o SQL do esquema para o Atlas
// (ADR 0022). As migrações são do Atlas: ninguém roda `drizzle-kit migrate`.
import { defineConfig } from "drizzle-kit";

export default defineConfig({
	dialect: "postgresql",
	schema: "./src/infrastructure/postgres/schema.ts",
});
