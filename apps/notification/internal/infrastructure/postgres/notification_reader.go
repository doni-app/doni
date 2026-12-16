package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/doni-app/doni/apps/notification/internal/application/port"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/apps/notification/internal/infrastructure/postgres/db"
	"github.com/doni-app/doni/libs/service-kit-go/id"
	pgkit "github.com/doni-app/doni/libs/service-kit-go/postgres"
)

// NotificationReader lê as notificações para as consultas (ADR 0047).
type NotificationReader struct {
	pool *pgxpool.Pool
}

var _ port.NotificationReader = (*NotificationReader)(nil)

// NewNotificationReader cria o leitor.
func NewNotificationReader(pool *pgxpool.Pool) *NotificationReader {
	return &NotificationReader{pool: pool}
}

// ListByUser usa o índice notifications_by_user: ordem por id decrescente,
// que no UUIDv7 é da mais nova para a mais antiga (ADR 0096).
func (r *NotificationReader) ListByUser(ctx context.Context, userID id.UserID, after *notification.ID, limit int) ([]port.NotificationView, error) {
	params := db.ListNotificationsByUserParams{UserID: userID.String(), RowLimit: int32(min(limit, 1000))} //nolint:gosec // limitado acima
	if after != nil {
		u := after.UUID()
		params.After = &u
	}
	rows, err := db.New(pgkit.Conn(ctx, r.pool)).ListNotificationsByUser(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	views := make([]port.NotificationView, 0, len(rows))
	for _, row := range rows {
		nid, err := notification.IDFromUUID(row.ID)
		if err != nil {
			return nil, fmt.Errorf("list notifications: %w", err)
		}
		views = append(views, port.NotificationView{
			ID:        nid,
			Kind:      notification.Kind(row.Kind),
			Status:    notification.Status(row.Status),
			CreatedAt: row.CreatedAt,
		})
	}
	return views, nil
}
