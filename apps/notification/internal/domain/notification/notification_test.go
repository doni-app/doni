package notification_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

var (
	ana = id.MustParseUserID("345377791925026818")
	t0  = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
)

func TestNewWelcome_StartsPendingForThePerson(t *testing.T) {
	n := notification.NewWelcome(ana, t0)

	s := n.Snapshot()
	assert.False(t, s.ID.IsZero())
	assert.Equal(t, ana, s.UserID)
	assert.Equal(t, notification.KindWelcome, s.Kind)
	assert.Equal(t, notification.StatusPending, s.Status)
	assert.Equal(t, t0, s.CreatedAt)
	assert.True(t, n.IsNew())
}

func TestMarkSent_ChangesAPendingNotification(t *testing.T) {
	n := notification.NewWelcome(ana, t0)
	later := t0.Add(time.Minute)

	require.NoError(t, n.MarkSent(later))

	assert.Equal(t, notification.StatusSent, n.Status())
	assert.Equal(t, later, n.Snapshot().UpdatedAt)
}

func TestMarkSentAndFailed_OnlyFromPending(t *testing.T) {
	sent := notification.NewWelcome(ana, t0)
	require.NoError(t, sent.MarkSent(t0))
	failed := notification.NewWelcome(ana, t0)
	require.NoError(t, failed.MarkFailed(t0))

	require.ErrorIs(t, sent.MarkFailed(t0), notification.ErrNotPending)
	require.ErrorIs(t, sent.MarkSent(t0), notification.ErrNotPending)
	require.ErrorIs(t, failed.MarkSent(t0), notification.ErrNotPending)
	assert.Equal(t, notification.StatusFailed, failed.Status())
}

func TestRehydrate_KeepsTheStateAndIsNotNew(t *testing.T) {
	original := notification.NewWelcome(ana, t0).Snapshot()

	n := notification.Rehydrate(original)

	assert.Equal(t, original, n.Snapshot())
	assert.False(t, n.IsNew())
}
