-- Tabela inbox (ADR 0078): os eventos que o serviço já processou.
-- O consumidor do kit insere o ce_id do evento na mesma transação do caso
-- de uso. Se o id já está aqui, o evento é repetido e é ignorado.
-- O kit TS ganha a mesma tabela quando tiver o primeiro consumidor.
CREATE TABLE inbox (
	event_id uuid PRIMARY KEY,
	topic text NOT NULL,
	received_at timestamptz NOT NULL DEFAULT now()
);
