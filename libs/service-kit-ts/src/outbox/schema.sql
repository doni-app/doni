-- Tabela outbox (ADRs 0020 e 0022), igual em todos os serviços e linguagens.
-- O serviço só insere, na mesma transação da mudança. O Debezium lê pelo WAL
-- e publica no Kafka com o Outbox Event Router:
--   topic        → tópico (doni.<contexto>.v1)
--   aggregate_id → chave da mensagem (ordem por agregado). Texto, porque o
--                  id do usuário é o `sub` do Zitadel, e não um UUID (ADR 0095)
--   payload      → corpo (Protobuf)
--   id, type, source, occurred_at, traceparent, specversion → headers ce_id,
--   ce_type, ce_source, ce_time, traceparent e ce_specversion (CloudEvents
--   binário, ADR 0009)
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
	payload bytea NOT NULL,
	-- O serviço não escreve: o Postgres põe 1.0 e o Debezium copia para o
	-- header ce_specversion. Fixo no conector, o Kafka Connect leria 1.0 como
	-- número e gravaria "1".
	specversion text NOT NULL DEFAULT '1.0'
);
