package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/apps/notification/internal/infrastructure/postgres"
	"github.com/doni-app/doni/libs/service-kit-go/id"
	"github.com/doni-app/doni/libs/service-kit-go/kittest"
	pgkit "github.com/doni-app/doni/libs/service-kit-go/postgres"
)

var (
	ana = id.MustParseUserID("345377791925026818")
	bia = id.MustParseUserID("345377791925026819")
	t0  = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
)

func database(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return kittest.Postgres(t, kittest.Migrations(t, "../../../migrations")...)
}

func TestRepository_SavesAndTheReaderLists(t *testing.T) {
	pool := database(t)
	repo := postgres.NewNotificationRepository(pool)
	ctx := context.Background()
	n := notification.NewWelcome(ana, t0)

	require.NoError(t, repo.Save(ctx, n))

	views, err := postgres.NewNotificationReader(pool).ListByUser(ctx, ana, nil, 10)
	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, n.ID(), views[0].ID)
	assert.Equal(t, notification.KindWelcome, views[0].Kind)
	assert.Equal(t, notification.StatusPending, views[0].Status)
	assert.True(t, t0.Equal(views[0].CreatedAt))
}

func TestRepository_SecondWelcomeIsADomainErrorWithoutBreakingTheTransaction(t *testing.T) {
	pool := database(t)
	repo := postgres.NewNotificationRepository(pool)
	ctx := context.Background()
	require.NoError(t, repo.Save(ctx, notification.NewWelcome(ana, t0)))

	// Dentro de uma transação, como no consumidor: o erro não pode abortá-la.
	err := pgkit.NewTransactor(pool).Do(ctx, func(ctx context.Context) error {
		require.ErrorIs(t, repo.Save(ctx, notification.NewWelcome(ana, t0)), notification.ErrWelcomeAlreadyExists)
		return repo.Save(ctx, notification.NewWelcome(bia, t0))
	})

	require.NoError(t, err, "a transação continua e faz COMMIT")
	views, err := postgres.NewNotificationReader(pool).ListByUser(ctx, bia, nil, 10)
	require.NoError(t, err)
	assert.Len(t, views, 1)
}

func TestRepository_SavesTheStatusChange(t *testing.T) {
	pool := database(t)
	repo := postgres.NewNotificationRepository(pool)
	ctx := context.Background()
	n := notification.NewWelcome(ana, t0)
	require.NoError(t, repo.Save(ctx, n))

	saved := notification.Rehydrate(n.Snapshot())
	require.NoError(t, saved.MarkSent(t0.Add(time.Minute)))
	require.NoError(t, repo.Save(ctx, saved))

	views, err := postgres.NewNotificationReader(pool).ListByUser(ctx, ana, nil, 10)
	require.NoError(t, err)
	assert.Equal(t, notification.StatusSent, views[0].Status)
}

func TestReader_PagesWithTheCursorAndOnlyForThePerson(t *testing.T) {
	pool := database(t)
	ctx := context.Background()
	// Hoje só existe a boas-vindas, uma por pessoa. Para ter uma lista com
	// várias, este banco de teste fica sem o índice único.
	_, err := pool.Exec(ctx, "DROP INDEX notifications_one_welcome_per_user")
	require.NoError(t, err)
	repo := postgres.NewNotificationRepository(pool)
	var created []notification.ID
	for range 3 {
		n := notification.NewWelcome(ana, t0)
		require.NoError(t, repo.Save(ctx, n))
		created = append(created, n.ID())
	}
	require.NoError(t, repo.Save(ctx, notification.NewWelcome(bia, t0)))
	reader := postgres.NewNotificationReader(pool)

	first, err := reader.ListByUser(ctx, ana, nil, 2)
	require.NoError(t, err)
	last := first[len(first)-1].ID
	rest, err := reader.ListByUser(ctx, ana, &last, 2)
	require.NoError(t, err)

	got := []notification.ID{first[0].ID, first[1].ID, rest[0].ID}
	assert.Equal(t, []notification.ID{created[2], created[1], created[0]}, got, "da mais nova para a mais antiga, sem a da Bia")
	assert.Len(t, rest, 1)
}
