-- name: InsertNotification :execrows
-- Sem linha inserida: a pessoa já tem a boas-vindas (o índice único).
INSERT INTO notifications (id, user_id, kind, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT DO NOTHING;

-- name: UpdateNotificationStatus :exec
UPDATE notifications SET status = $2, updated_at = $3 WHERE id = $1;

-- name: ListNotificationsByUser :many
SELECT id, kind, status, created_at
FROM notifications
WHERE user_id = sqlc.arg(user_id)
	AND (sqlc.narg(after)::uuid IS NULL OR id < sqlc.narg(after))
ORDER BY id DESC
LIMIT sqlc.arg(row_limit);
