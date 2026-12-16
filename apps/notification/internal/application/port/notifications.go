// Package port tem as interfaces que a aplicação usa (ADR 0046). Os
// adaptadores ficam em infrastructure/; os fakes dos testes, em fake/.
package port

import (
	"context"
	"time"

	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

// NotificationRepository grava o agregado (ADR 0055).
type NotificationRepository interface {
	// Save insere uma notificação nova ou grava a mudança de estado.
	// Uma segunda boas-vindas para a mesma pessoa devolve
	// notification.ErrWelcomeAlreadyExists.
	Save(ctx context.Context, n *notification.Notification) error
}

// NotificationView é uma notificação como as consultas a mostram (ADR 0047).
type NotificationView struct {
	ID        notification.ID
	Kind      notification.Kind
	Status    notification.Status
	CreatedAt time.Time
}

// NotificationReader lê as notificações para as consultas, sem o agregado.
type NotificationReader interface {
	// ListByUser devolve até limit notificações da pessoa, das mais novas
	// para as mais antigas. Com after, começa depois dele.
	ListByUser(ctx context.Context, userID id.UserID, after *notification.ID, limit int) ([]NotificationView, error)
}
