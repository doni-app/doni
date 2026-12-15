package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/kittest"
	"github.com/doni-app/doni/libs/service-kit-go/postgres"
)

const schema = `CREATE TABLE items (name text PRIMARY KEY)`

// repo imita um repositório: abre a própria transação com Do.
type repo struct {
	pool *pgxpool.Pool
	tx   *postgres.Transactor
}

func (r repo) save(ctx context.Context, name string) error {
	return r.tx.Do(ctx, func(ctx context.Context) error {
		_, err := postgres.Conn(ctx, r.pool).Exec(ctx, "INSERT INTO items VALUES ($1)", name)
		return err
	})
}

func count(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	require.NoError(t, pool.QueryRow(context.Background(), "SELECT count(*) FROM items").Scan(&n))
	return n
}

func setup(t *testing.T) (*pgxpool.Pool, repo) {
	t.Helper()
	pool := kittest.Postgres(t, schema)
	return pool, repo{pool: pool, tx: postgres.NewTransactor(pool)}
}

func TestDo_CommitsWhenTheFunctionSucceeds(t *testing.T) {
	pool, r := setup(t)

	require.NoError(t, r.save(context.Background(), "a"))

	assert.Equal(t, 1, count(t, pool))
}

func TestDo_RollsBackEverythingInsideOnError(t *testing.T) {
	pool, r := setup(t)
	boom := errors.New("boom")

	err := r.tx.Do(context.Background(), func(ctx context.Context) error {
		require.NoError(t, r.save(ctx, "a")) // entra na transação de fora
		require.NoError(t, r.save(ctx, "b"))
		return boom
	})

	require.ErrorIs(t, err, boom)
	assert.Equal(t, 0, count(t, pool))
}

func TestDo_RollsBackOnPanic(t *testing.T) {
	pool, r := setup(t)

	assert.Panics(t, func() {
		_ = r.tx.Do(context.Background(), func(ctx context.Context) error {
			_ = r.save(ctx, "a")
			panic("bug")
		})
	})

	assert.Equal(t, 0, count(t, pool))
}

func TestDo_InnerErrorStillRollsBackTheOuterTransaction(t *testing.T) {
	pool, r := setup(t)

	err := r.tx.Do(context.Background(), func(ctx context.Context) error {
		require.NoError(t, r.save(ctx, "a"))
		return r.save(ctx, "a") // chave duplicada
	})

	require.Error(t, err)
	assert.Equal(t, 0, count(t, pool))
}

func TestConn_OutsideATransactionUsesThePool(t *testing.T) {
	pool, _ := setup(t)
	ctx := context.Background()

	_, inTx := postgres.TxFrom(ctx)
	assert.False(t, inTx)
	_, err := postgres.Conn(ctx, pool).Exec(ctx, "INSERT INTO items VALUES ('a')")
	require.NoError(t, err)
	assert.Equal(t, 1, count(t, pool))
}

func TestNewPool_ConnectsAndCheckPasses(t *testing.T) {
	existing, _ := setup(t)

	pool, err := postgres.NewPool(context.Background(), kittest.PostgresURL(existing))
	require.NoError(t, err)
	defer pool.Close()

	require.NoError(t, postgres.Check(pool)(context.Background()))
}

func TestNewPool_InvalidURLDoesNotLeakThePassword(t *testing.T) {
	_, err := postgres.NewPool(context.Background(), "postgres://user:s3cr3t@host:notaport/db")

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "s3cr3t")
}

func TestCheck_FailsWhenTheDatabaseIsDown(t *testing.T) {
	pool, err := postgres.NewPool(context.Background(), "postgres://u:p@127.0.0.1:1/db?connect_timeout=1")
	require.NoError(t, err)
	defer pool.Close()

	require.Error(t, postgres.Check(pool)(context.Background()))
}
