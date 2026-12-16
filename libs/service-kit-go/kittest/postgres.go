// Package kittest sobe Postgres e Kafka de verdade para os testes
// (ADR 0036), com o Testcontainers, e assina tokens no lugar do Zitadel
// (Issuer). Só os testes importam este pacote.
//
//	pool := kittest.Postgres(t, schemaSQL) // banco novo e vazio para este teste
//
// Cada binário de teste sobe um container só, na primeira chamada, e cada
// chamada cria um database novo nele. O Testcontainers remove o container
// quando o processo termina.
package kittest

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// PostgresImage é a mesma versão do kit TS e do CloudNativePG local.
const PostgresImage = "postgres:18.7-alpine"

var (
	pgOnce sync.Once
	pgURL  string
	pgErr  error
	pgSeq  atomic.Int64
)

// Postgres cria um database novo, roda os SQLs dados e devolve o pool.
func Postgres(t testing.TB, schemas ...string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pgOnce.Do(func() {
		c, err := postgres.Run(ctx, PostgresImage,
			postgres.WithDatabase("kittest"),
			postgres.WithUsername("kittest"),
			postgres.WithPassword("kittest"),
			postgres.BasicWaitStrategies(),
		)
		if err != nil {
			pgErr = err
			return
		}
		pgURL, pgErr = c.ConnectionString(ctx, "sslmode=disable")
	})
	if pgErr != nil {
		t.Fatalf("kittest: start postgres: %v", pgErr)
	}

	name := fmt.Sprintf("test_%d", pgSeq.Add(1))
	admin, err := pgx.Connect(ctx, pgURL)
	if err != nil {
		t.Fatalf("kittest: connect: %v", err)
	}
	defer func() { _ = admin.Close(ctx) }()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("kittest: create database: %v", err)
	}

	u, err := url.Parse(pgURL)
	if err != nil {
		t.Fatalf("kittest: parse url: %v", err)
	}
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatalf("kittest: pool: %v", err)
	}
	t.Cleanup(pool.Close)
	for _, sql := range schemas {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("kittest: apply schema: %v", err)
		}
	}
	return pool
}

// PostgresURL devolve a URL do database do pool (para testar NewPool).
func PostgresURL(pool *pgxpool.Pool) string {
	return pool.Config().ConnString()
}
