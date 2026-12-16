package kafka_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
	"github.com/doni-app/doni/libs/service-kit-go/consumer"

	"github.com/doni-app/doni/apps/notification/internal/application/command"
	"github.com/doni-app/doni/apps/notification/internal/entrypoint/kafka"
)

// createWelcome guarda o Input recebido e devolve o erro dado.
type createWelcome struct {
	got []command.CreateWelcomeInput
	err error
}

func (c *createWelcome) Execute(_ context.Context, in command.CreateWelcomeInput) (command.CreateWelcomeOutput, error) {
	c.got = append(c.got, in)
	return command.CreateWelcomeOutput{Created: c.err == nil}, c.err
}

const userRegistered = "doni.identity.v1.UserRegistered"

func message(t *testing.T, e proto.Message) consumer.Message {
	t.Helper()
	payload, err := proto.Marshal(e)
	require.NoError(t, err)
	return consumer.Message{Type: userRegistered, Topic: kafka.IdentityTopic, Payload: payload}
}

func TestHandlers_UserRegisteredCreatesTheWelcome(t *testing.T) {
	uc := &createWelcome{}
	handle := kafka.Handlers(kafka.UseCases{CreateWelcome: uc})[userRegistered]
	require.NotNil(t, handle, "o ce_type é o nome completo no .proto")

	err := handle(context.Background(), message(t, &identityv1.UserRegistered{
		UserId: "345377791925026818", OccurredAt: timestamppb.Now(),
	}))

	require.NoError(t, err)
	require.Len(t, uc.got, 1)
	assert.Equal(t, "345377791925026818", uc.got[0].UserID.String())
}

func TestHandlers_BadEventsGoStraightToTheDLQ(t *testing.T) {
	uc := &createWelcome{}
	handle := kafka.Handlers(kafka.UseCases{CreateWelcome: uc})[userRegistered]

	notProto := consumer.Message{Type: userRegistered, Payload: []byte{0xff, 0xff}}
	badUser := message(t, &identityv1.UserRegistered{UserId: "ana@x.com"})

	for name, m := range map[string]consumer.Message{"não decodifica": notProto, "user_id errado": badUser} {
		err := handle(context.Background(), m)
		assert.True(t, consumer.IsPermanent(err), name)
	}
	assert.Empty(t, uc.got)
}

func TestHandlers_OtherErrorsAreRetried(t *testing.T) {
	uc := &createWelcome{err: errors.New("connection refused")}
	handle := kafka.Handlers(kafka.UseCases{CreateWelcome: uc})[userRegistered]

	err := handle(context.Background(), message(t, &identityv1.UserRegistered{UserId: "1", OccurredAt: timestamppb.Now()}))

	require.Error(t, err)
	assert.False(t, consumer.IsPermanent(err))
}
