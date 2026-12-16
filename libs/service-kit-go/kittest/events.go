package kittest

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/proto"
)

// CloudEvent monta um registro como a outbox publica (ADR 0009): o envelope
// CloudEvents nos headers (ce_*) e o evento em Protobuf no valor. O ce_type
// é o nome completo da mensagem; o ce_id é o eventID dado.
//
//	rec := kittest.CloudEvent(t, "doni.identity.v1", userID, uuid.NewV7(), &identityv1.UserRegistered{…})
//	kittest.Produce(t, broker, rec)
func CloudEvent(t testing.TB, topic, key string, eventID uuid.UUID, msg proto.Message) *kgo.Record {
	t.Helper()
	payload, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("kittest: marshal event: %v", err)
	}
	return &kgo.Record{
		Topic: topic,
		Key:   []byte(key),
		Value: payload,
		Headers: []kgo.RecordHeader{
			{Key: "ce_specversion", Value: []byte("1.0")},
			{Key: "ce_id", Value: []byte(eventID.String())},
			{Key: "ce_type", Value: []byte(msg.ProtoReflect().Descriptor().FullName())},
			{Key: "ce_source", Value: []byte("kittest")},
			{Key: "ce_time", Value: []byte(time.Now().UTC().Format(time.RFC3339Nano))},
			{Key: "content-type", Value: []byte("application/protobuf")},
		},
	}
}

// Produce publica os registros, na ordem, e espera o broker confirmar.
func Produce(t testing.TB, broker string, records ...*kgo.Record) {
	t.Helper()
	client, err := kgo.NewClient(kgo.SeedBrokers(broker))
	if err != nil {
		t.Fatalf("kittest: kafka client: %v", err)
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.ProduceSync(ctx, records...).FirstErr(); err != nil {
		t.Fatalf("kittest: produce: %v", err)
	}
}
