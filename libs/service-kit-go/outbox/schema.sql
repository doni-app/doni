-- Tabela outbox (ADRs 0020 e 0022), igual em todos os serviços e linguagens.
-- Cópia da referência em libs/service-kit-ts/src/outbox/schema.sql: o Go só
-- embute arquivos de dentro do próprio módulo. O teste schema_test.go falha
-- se as duas ficarem diferentes.
-- O serviço só insere, na mesma transação da mudança; o Debezium lê pelo WAL
-- e publica no Kafka com o Outbox Event Router (colunas → headers CloudEvents).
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
