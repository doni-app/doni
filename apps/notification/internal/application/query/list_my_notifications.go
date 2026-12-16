// Package query tem os casos de uso que só leem (ADR 0047).
package query

import (
	"context"

	"github.com/doni-app/doni/apps/notification/internal/application/port"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/libs/service-kit-go/id"
	"github.com/doni-app/doni/libs/service-kit-go/page"
)

// ListMyNotificationsInput é uma página das notificações de quem está logado.
type ListMyNotificationsInput struct {
	UserID id.UserID
	// Size já vem pronto do page.Size (de 1 a 50).
	Size int
	// After é o último item da página anterior; nil na primeira.
	After *notification.ID
}

// ListMyNotificationsOutput é a página.
type ListMyNotificationsOutput struct {
	Items []port.NotificationView
	// Next é o cursor da próxima página; nil quando acabou (ADR 0096).
	Next *notification.ID
}

// ListMyNotifications lista as notificações, das mais novas para as mais antigas.
type ListMyNotifications struct {
	Notifications port.NotificationReader
}

// Execute busca um item a mais que o tamanho da página, para saber se há próxima.
func (q ListMyNotifications) Execute(ctx context.Context, in ListMyNotificationsInput) (ListMyNotificationsOutput, error) {
	rows, err := q.Notifications.ListByUser(ctx, in.UserID, in.After, in.Size+1)
	if err != nil {
		return ListMyNotificationsOutput{}, err
	}
	items, more := page.Trim(rows, in.Size)
	out := ListMyNotificationsOutput{Items: items}
	if more {
		last := items[len(items)-1].ID
		out.Next = &last
	}
	return out, nil
}
