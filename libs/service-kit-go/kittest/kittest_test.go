package kittest_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/proto"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"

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

func TestMigrations_ReadsTheSQLFilesInOrderAndSkipsAtlasSum(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	write("20261216000000_second.sql", "INSERT INTO t VALUES (2);")
	write("20261215000000_first.sql", "CREATE TABLE t (x int);")
	write("atlas.sum", "h1:abc")

	sqls := kittest.Migrations(t, dir)

	require.Equal(t, []string{"CREATE TABLE t (x int);", "INSERT INTO t VALUES (2);"}, sqls)
	pool := kittest.Postgres(t, sqls...)
	var x int
	require.NoError(t, pool.QueryRow(context.Background(), "SELECT x FROM t").Scan(&x))
	require.Equal(t, 2, x)
}

func TestCloudEvent_CarriesTheEnvelopeAndTheProtobuf(t *testing.T) {
	eventID := uuid.NewV7()

	rec := kittest.CloudEvent(t, "doni.identity.v1", "1", eventID, &identityv1.UserRegistered{UserId: "1"})

	headers := map[string]string{}
	for _, h := range rec.Headers {
		headers[h.Key] = string(h.Value)
	}
	require.Equal(t, eventID.String(), headers["ce_id"])
	require.Equal(t, "doni.identity.v1.UserRegistered", headers["ce_type"])
	var got identityv1.UserRegistered
	require.NoError(t, proto.Unmarshal(rec.Value, &got))
	require.Equal(t, "1", got.GetUserId())
}
