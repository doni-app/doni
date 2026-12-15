package kittest_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/doni-app/doni/libs/service-kit-go/kittest"
)

func TestKafka_ProducesAndConsumes(t *testing.T) {
	broker := kittest.Kafka(t)
	kittest.CreateTopics(t, broker, "kittest.smoke")
	client, err := kgo.NewClient(kgo.SeedBrokers(broker), kgo.ConsumeTopics("kittest.smoke"))
	require.NoError(t, err)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	require.NoError(t, client.ProduceSync(ctx, &kgo.Record{Topic: "kittest.smoke", Value: []byte("oi")}).FirstErr())
	fetches := client.PollFetches(ctx)

	require.NoError(t, fetches.Err())
	require.Equal(t, "oi", string(fetches.Records()[0].Value))
}

func TestPostgres_GivesEachCallAFreshDatabase(t *testing.T) {
	a := kittest.Postgres(t, "CREATE TABLE t (x int)")
	b := kittest.Postgres(t)

	_, err := a.Exec(context.Background(), "INSERT INTO t VALUES (1)")
	require.NoError(t, err)
	_, err = b.Exec(context.Background(), "SELECT * FROM t")
	require.Error(t, err, "a tabela só existe no database de a")
}
