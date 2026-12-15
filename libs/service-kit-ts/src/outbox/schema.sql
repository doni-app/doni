-- Tabela outbox (ADRs 0020 e 0022), igual em todos os serviços e linguagens.
-- O serviço só insere, na mesma transação da mudança. O Debezium lê pelo WAL
-- e publica no Kafka com o Outbox Event Router:
--   topic        → tópico (doni.<contexto>.v1)
--   aggregate_id → chave da mensagem (ordem por agregado). Texto, porque o
--                  id do usuário é o `sub` do Zitadel, e não um UUID (ADR 0095)
--   payload      → corpo (Protobuf)
--   id, type, source, occurred_at, traceparent → headers ce_id, ce_type,
--   ce_source, ce_time e traceparent (CloudEvents binário, ADR 0009)
-- No TypeScript, a fonte é a tabela Drizzle em index.ts; este arquivo é a
-- referência para as outras linguagens e para o teste que confere as duas.
CREATE TABLE outbox (
	id uuid PRIMARY KEY,
	topic text NOT NULL,
	aggregate_id text NOT NULL,
	type text NOT NULL,
	source text NOT NULL,
	occurred_at timestamptz NOT NULL,
	traceparent text,
	payload bytea NOT NULL
);
