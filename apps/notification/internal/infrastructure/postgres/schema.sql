-- Como o banco do notification deve ficar (ADR 0022). Mude aqui e gere a
-- migração com `nx run notification:db:diff --name=<o_que_mudou>`.
-- A inbox vem do kit (libs/service-kit-go/consumer/inbox.sql).

-- O agregado Notification. Sem dados pessoais: só o user_id (ADR 0049).
CREATE TABLE notifications (
	id uuid PRIMARY KEY,
	-- O sub do Zitadel (ADR 0095).
	user_id text NOT NULL,
	kind text NOT NULL CHECK (kind IN ('welcome')),
	status text NOT NULL CHECK (status IN ('pending', 'sent', 'failed')),
	created_at timestamptz NOT NULL,
	updated_at timestamptz NOT NULL
);

-- Uma boas-vindas por pessoa.
CREATE UNIQUE INDEX notifications_one_welcome_per_user ON notifications (user_id) WHERE kind = 'welcome';

-- As notificações de uma pessoa, das mais novas para as mais antigas (ADR 0096).
CREATE INDEX notifications_by_user ON notifications (user_id, id DESC);
