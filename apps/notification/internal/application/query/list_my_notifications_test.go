package query_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/apps/notification/internal/application/fake"
	"github.com/doni-app/doni/apps/notification/internal/application/query"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

var (
	ana = id.MustParseUserID("345377791925026818")
	bia = id.MustParseUserID("345377791925026819")
	t0  = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
)

// three cria três notificações da Ana, na ordem de criação, e uma da Bia.
func three() (*fake.Notifications, []notification.ID) {
	var ns []*notification.Notification
	for i := range 3 {
		ns = append(ns, notification.NewWelcome(ana, t0.Add(time.Duration(i)*time.Minute)))
	}
	repo := fake.NewNotifications(append(ns, notification.NewWelcome(bia, t0))...)
	return repo, []notification.ID{ns[0].ID(), ns[1].ID(), ns[2].ID()}
}

func ids(items []query.ListMyNotificationsOutput) []notification.ID {
	var out []notification.ID
	for _, page := range items {
		for _, v := range page.Items {
			out = append(out, v.ID)
		}
	}
	return out
}

func TestListMyNotifications_PagesFromNewestToOldest(t *testing.T) {
	repo, created := three()
	uc := query.ListMyNotifications{Notifications: repo}
	ctx := context.Background()

	first, err := uc.Execute(ctx, query.ListMyNotificationsInput{UserID: ana, Size: 2})
	require.NoError(t, err)
	require.NotNil(t, first.Next)
	second, err := uc.Execute(ctx, query.ListMyNotificationsInput{UserID: ana, Size: 2, After: first.Next})
	require.NoError(t, err)

	assert.Nil(t, second.Next, "acabou")
	assert.Equal(t, []notification.ID{created[2], created[1], created[0]}, ids([]query.ListMyNotificationsOutput{first, second}))
}

func TestListMyNotifications_ExactPageHasNoNext(t *testing.T) {
	repo, _ := three()

	out, err := query.ListMyNotifications{Notifications: repo}.Execute(context.Background(), query.ListMyNotificationsInput{UserID: ana, Size: 3})

	require.NoError(t, err)
	assert.Len(t, out.Items, 3)
	assert.Nil(t, out.Next)
}

func TestListMyNotifications_EmptyForSomeoneWithout(t *testing.T) {
	repo, _ := three()
	nobody := id.MustParseUserID("1")

	out, err := query.ListMyNotifications{Notifications: repo}.Execute(context.Background(), query.ListMyNotificationsInput{UserID: nobody, Size: 20})

	require.NoError(t, err)
	assert.Empty(t, out.Items)
	assert.Nil(t, out.Next)
}
