package command_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/apps/notification/internal/application/command"
	"github.com/doni-app/doni/apps/notification/internal/application/fake"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

var (
	ana = id.MustParseUserID("345377791925026818")
	t0  = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
)

func TestCreateWelcome_CreatesAPendingWelcome(t *testing.T) {
	repo := fake.NewNotifications()
	uc := command.CreateWelcome{Notifications: repo, Clock: fake.Clock{T: t0}}

	out, err := uc.Execute(context.Background(), command.CreateWelcomeInput{UserID: ana})

	require.NoError(t, err)
	assert.True(t, out.Created)
	saved := repo.All()
	require.Len(t, saved, 1)
	assert.Equal(t, ana, saved[0].UserID)
	assert.Equal(t, notification.KindWelcome, saved[0].Kind)
	assert.Equal(t, notification.StatusPending, saved[0].Status)
	assert.Equal(t, t0, saved[0].CreatedAt)
}

func TestCreateWelcome_DoesNothingWhenThePersonAlreadyHasOne(t *testing.T) {
	repo := fake.NewNotifications(notification.NewWelcome(ana, t0))
	uc := command.CreateWelcome{Notifications: repo, Clock: fake.Clock{T: t0.Add(time.Hour)}}

	out, err := uc.Execute(context.Background(), command.CreateWelcomeInput{UserID: ana})

	require.NoError(t, err)
	assert.False(t, out.Created)
	assert.Len(t, repo.All(), 1)
}

func TestCreateWelcome_PassesOtherErrorsOn(t *testing.T) {
	down := errors.New("connection refused")
	repo := fake.NewNotifications()
	repo.Err = down
	uc := command.CreateWelcome{Notifications: repo, Clock: fake.Clock{T: t0}}

	_, err := uc.Execute(context.Background(), command.CreateWelcomeInput{UserID: ana})

	require.ErrorIs(t, err, down)
}
