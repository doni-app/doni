// Package postgres tem os adaptadores do notification para o Postgres, com o
// código gerado pelo sqlc em db/ (ADR 0022).
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/doni-app/doni/apps/notification/internal/application/port"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/apps/notification/internal/infrastructure/postgres/db"
	pgkit "github.com/doni-app/doni/libs/service-kit-go/postgres"
)

// NotificationRepository grava o agregado Notification.
type NotificationRepository struct {
	pool *pgxpool.Pool
}

var _ port.NotificationRepository = (*NotificationRepository)(nil)

// NewNotificationRepository cria o repositório.
func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{pool: pool}
}

// Save insere a notificação nova ou grava a mudança de estado. Usa a
// transação do ctx, se houver: no consumidor, a mesma da inbox (ADR 0078).
// Uma gravação só, então não abre transação própria. Quando o agregado
// publicar eventos, o Save abre uma com pgkit.Transactor.Do e grava a outbox
// junto (ADR 0055).
func (r *NotificationRepository) Save(ctx context.Context, n *notification.Notification) error {
	q := db.New(pgkit.Conn(ctx, r.pool))
	s := n.Snapshot()
	if !n.IsNew() {
		if err := q.UpdateNotificationStatus(ctx, db.UpdateNotificationStatusParams{
			ID: s.ID.UUID(), Status: string(s.Status), UpdatedAt: s.UpdatedAt,
		}); err != nil {
			return fmt.Errorf("update notification: %w", err)
		}
		return nil
	}
	// ON CONFLICT DO NOTHING, e não um erro de chave única: um erro abortaria
	// a transação da inbox, e o evento não seria confirmado.
	inserted, err := q.InsertNotification(ctx, db.InsertNotificationParams{
		ID:        s.ID.UUID(),
		UserID:    s.UserID.String(),
		Kind:      string(s.Kind),
		Status:    string(s.Status),
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}
	if inserted == 0 {
		// O id é novo (UUIDv7), então o conflito só pode ser o índice
		// notifications_one_welcome_per_user.
		return notification.ErrWelcomeAlreadyExists
	}
	return nil
}
