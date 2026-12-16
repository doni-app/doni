package app_test

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
	notificationv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1"
	"github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1/notificationv1connect"
	"github.com/doni-app/doni/libs/service-kit-go/kittest"

	"github.com/doni-app/doni/apps/notification/internal/app"
)

const (
	ana = "345377791925026818"
	bia = "345377791925026819"
)

var seq atomic.Int64

// service sobe o notification inteiro: Postgres com as migrações, Kafka de
// verdade, HTTP numa porta livre e o emissor de tokens no lugar do Zitadel.
type service struct {
	url    string
	broker string
	topic  string
	dlq    string
	pool   *pgxpool.Pool
	issuer *kittest.Issuer
}

func start(t *testing.T) *service {
	t.Helper()
	n := seq.Add(1)
	s := &service{
		broker: kittest.Kafka(t),
		pool:   kittest.Postgres(t, kittest.Migrations(t, "../../migrations")...),
		issuer: kittest.NewIssuer(t),
		topic:  fmt.Sprintf("doni.identity%d.v1", n),
	}
	name := fmt.Sprintf("notification%d", n)
	s.dlq = "doni.dlq." + name
	kittest.CreateTopics(t, s.broker, s.topic, s.dlq)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	s.url = "http://" + listener.Addr().String()

	authOpts := s.issuer.AuthOptions()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- app.Run(ctx, app.Config{
			DatabaseURL:  kittest.PostgresURL(s.pool),
			KafkaBrokers: []string{s.broker},
		}, app.Overrides{
			Auth:          &authOpts,
			Listener:      listener,
			IdentityTopic: s.topic,
			ConsumerName:  name,
			Backoff:       []time.Duration{10 * time.Millisecond},
			LogWriter:     &bytes.Buffer{},
		})
	}()
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})
	return s
}

func (s *service) registered(t *testing.T, eventID uuid.UUID, userID string) *kgo.Record {
	t.Helper()
	return kittest.CloudEvent(t, s.topic, userID, eventID, &identityv1.UserRegistered{
		UserId: userID, OccurredAt: timestamppb.Now(),
	})
}

func (s *service) list(t *testing.T, sub string) []*notificationv1.Notification {
	t.Helper()
	client := notificationv1connect.NewNotificationServiceClient(
		connect.NewClient(connecthttp.NewTransport(http.DefaultClient, s.url)))
	res, err := client.ListMyNotifications(kittest.WithToken(t.Context(), s.issuer.Token(t, sub)),
		&notificationv1.ListMyNotificationsRequest{})
	require.NoError(t, err)
	return res.GetNotifications()
}

func (s *service) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, s.pool.QueryRow(t.Context(), sql, args...).Scan(&n))
	return n
}

func TestUserRegisteredCreatesOneWelcomeVisibleOverTheRPC(t *testing.T) {
	s := start(t)
	first := uuid.NewV7()

	kittest.Produce(t, s.broker,
		s.registered(t, first, ana),
		s.registered(t, first, ana),        // o mesmo evento de novo: a inbox ignora
		s.registered(t, uuid.NewV7(), ana), // outro evento da Ana (o seed rodou de novo)
		s.registered(t, uuid.NewV7(), bia),
	)

	// Um evento por vez, na ordem: quando a Bia aparece, os da Ana já passaram.
	require.Eventually(t, func() bool { return len(s.list(t, bia)) == 1 }, 30*time.Second, 100*time.Millisecond)
	mine := s.list(t, ana)
	require.Len(t, mine, 1)
	assert.Equal(t, notificationv1.NotificationKind_NOTIFICATION_KIND_WELCOME, mine[0].GetKind())
	assert.Equal(t, notificationv1.NotificationStatus_NOTIFICATION_STATUS_PENDING, mine[0].GetStatus())
	assert.Equal(t, 3, s.count(t, "SELECT count(*) FROM inbox"), "três eventos diferentes")
}

func TestAnEventThatDoesNotDecodeGoesToTheDLQ(t *testing.T) {
	s := start(t)
	bad := s.registered(t, uuid.NewV7(), ana)
	bad.Value = []byte{0xff, 0xff}

	kittest.Produce(t, s.broker, bad)

	client, err := kgo.NewClient(kgo.SeedBrokers(s.broker), kgo.ConsumeTopics(s.dlq))
	require.NoError(t, err)
	defer client.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	fetches := client.PollFetches(ctx)
	require.NoError(t, fetches.Err())
	records := fetches.Records()
	require.Len(t, records, 1)
	headers := map[string]string{}
	for _, h := range records[0].Headers {
		headers[h.Key] = string(h.Value)
	}
	assert.Equal(t, s.topic, headers["doni_dlq_topic"])
	assert.Equal(t, "1", headers["doni_dlq_attempts"], "sem novas tentativas")
	assert.Equal(t, 0, s.count(t, "SELECT count(*) FROM notifications"))
}

func TestReadinessChecksPostgresAndKafka(t *testing.T) {
	s := start(t)

	res, err := http.Get(s.url + "/readyz")
	require.NoError(t, err)
	_ = res.Body.Close()

	assert.Equal(t, http.StatusOK, res.StatusCode)
}
