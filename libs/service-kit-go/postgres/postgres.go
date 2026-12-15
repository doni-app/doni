// Package postgres liga os serviços ao Postgres com o pgx (ADR 0022) e
// carrega a transação no context (ADR 0055).
//
// O repositório não recebe transação: pega a conexão do context com Conn.
// Se alguém de fora abriu uma transação (o consumidor do Kafka, com a
// inbox, ou um UnitOfWork), o repositório entra nela; se não, usa o pool.
//
//	func (r *DonationRepository) Save(ctx context.Context, d *donation.Donation) error {
//		return r.tx.Do(ctx, func(ctx context.Context) error {
//			q := sqlc.New(postgres.Conn(ctx, r.pool))
//			if err := q.UpsertDonation(ctx, toParams(d)); err != nil {
//				return err
//			}
//			return outbox.Insert(ctx, postgres.Conn(ctx, r.pool), rows...)
//		})
//	}
//
//	  consumidor: BEGIN ──▶ ctx com tx ──▶ inbox ──▶ caso de uso ──▶ repo.Save(ctx)
//	                                                                    │
//	                    tx.Do vê a tx no ctx e só roda a função ◀───────┘
//	  consumidor: COMMIT
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/doni-app/doni/libs/service-kit-go/health"
	"github.com/doni-app/doni/libs/service-kit-go/usecase"
)

// Querier é o que pgxpool.Pool e pgx.Tx têm em comum. É a mesma interface
// DBTX que o sqlc gera, então serve direto para sqlc.New.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	CopyFrom(ctx context.Context, table pgx.Identifier, columns []string, src pgx.CopyFromSource) (int64, error)
}

// NewPool abre o pool com cada consulta no rastro (otelpgx) e as métricas
// do pool. Não espera o banco: um banco fora do ar aparece no /readyz.
func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		// A mensagem do pgx pode trazer a senha da URL.
		return nil, errors.New("postgres: invalid DATABASE_URL")
	}
	cfg.ConnConfig.Tracer = otelpgx.NewTracer()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: create pool: %w", err)
	}
	if err := otelpgx.RecordStats(pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: record pool stats: %w", err)
	}
	return pool, nil
}

// Check é a verificação do /readyz.
func Check(pool *pgxpool.Pool) health.Check {
	return func(ctx context.Context) error { return pool.Ping(ctx) }
}

type txKey struct{}

// Conn devolve a transação do context, se houver, ou o pool.
func Conn(ctx context.Context, pool *pgxpool.Pool) Querier {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	return pool
}

// TxFrom devolve a transação do context, se houver.
func TxFrom(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	return tx, ok
}

// WithTx põe uma transação no context. O Transactor já faz isso; use direto
// só quando outro código abriu a transação.
func WithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// Transactor abre transações e as põe no context. É o usecase.UnitOfWork.
type Transactor struct {
	pool *pgxpool.Pool
}

var _ usecase.UnitOfWork = (*Transactor)(nil)

// NewTransactor cria o Transactor do pool.
func NewTransactor(pool *pgxpool.Pool) *Transactor { return &Transactor{pool: pool} }

// Do roda fn numa transação: COMMIT se fn devolver nil, ROLLBACK se devolver
// erro ou entrar em pânico. Se o ctx já tem uma transação, fn entra nela e
// quem abriu decide o COMMIT.
func (t *Transactor) Do(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	if _, ok := TxFrom(ctx); ok {
		return fn(ctx)
	}
	tx, err := t.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres: begin: %w", err)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(r)
		}
		if err != nil {
			// Sem cancelamento: o ROLLBACK precisa rodar mesmo se o ctx venceu.
			if rerr := tx.Rollback(context.WithoutCancel(ctx)); rerr != nil && !errors.Is(rerr, pgx.ErrTxClosed) {
				err = errors.Join(err, fmt.Errorf("postgres: rollback: %w", rerr))
			}
		}
	}()
	if err = fn(WithTx(ctx, tx)); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres: commit: %w", err)
	}
	return nil
}
