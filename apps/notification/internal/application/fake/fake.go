// Package fake tem as portas em memória para os testes dos casos de uso.
// Escritas à mão, sem biblioteca de mocks (docs/linguagens/go.md#testes).
package fake

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/doni-app/doni/apps/notification/internal/application/port"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

// Clock é uma hora fixa.
type Clock struct{ T time.Time }

// Now devolve a hora fixa.
func (c Clock) Now() time.Time { return c.T }

// Notifications guarda as notificações num mapa. É repositório e leitor,
// com a mesma regra do banco: uma boas-vindas por pessoa.
type Notifications struct {
	mu    sync.Mutex
	items map[notification.ID]notification.Snapshot
	// Err, se não for nil, é devolvido por todas as chamadas.
	Err error
}

// NewNotifications cria o fake, com as notificações dadas já gravadas.
func NewNotifications(existing ...*notification.Notification) *Notifications {
	f := &Notifications{items: map[notification.ID]notification.Snapshot{}}
	for _, n := range existing {
		f.items[n.ID()] = n.Snapshot()
	}
	return f
}

var (
	_ port.NotificationRepository = (*Notifications)(nil)
	_ port.NotificationReader     = (*Notifications)(nil)
)

// Save grava, recusando uma segunda boas-vindas.
func (f *Notifications) Save(_ context.Context, n *notification.Notification) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	s := n.Snapshot()
	if n.IsNew() && s.Kind == notification.KindWelcome {
		for _, other := range f.items {
			if other.UserID == s.UserID && other.Kind == notification.KindWelcome {
				return notification.ErrWelcomeAlreadyExists
			}
		}
	}
	f.items[s.ID] = s
	return nil
}

// ListByUser segue a ordem do banco: id decrescente (UUIDv7 = mais novo primeiro).
func (f *Notifications) ListByUser(_ context.Context, userID id.UserID, after *notification.ID, limit int) ([]port.NotificationView, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	var views []port.NotificationView
	for _, s := range f.items {
		if s.UserID != userID {
			continue
		}
		if after != nil && s.ID.String() >= after.String() {
			continue
		}
		views = append(views, port.NotificationView{ID: s.ID, Kind: s.Kind, Status: s.Status, CreatedAt: s.CreatedAt})
	}
	slices.SortFunc(views, func(a, b port.NotificationView) int { return cmp.Compare(b.ID.String(), a.ID.String()) })
	if len(views) > limit {
		views = views[:limit]
	}
	return views, nil
}

// All devolve tudo o que foi gravado, para o teste conferir.
func (f *Notifications) All() []notification.Snapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Collect(maps.Values(f.items))
}
