package kittest

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

// KafkaImage é o Kafka da Apache compilado com GraalVM: sobe em ~1 s e é a
// mesma versão do Strimzi 1.4 (ADR 0016). O módulo Kafka do Testcontainers
// só funciona com imagens da Confluent, por isso o container é montado aqui.
const KafkaImage = "apache/kafka-native:4.4.0"

var (
	kafkaOnce   sync.Once
	kafkaBroker string
	kafkaErr    error
)

// Kafka devolve o endereço do broker. Um container por binário de teste.
// Crie tópicos com nomes próprios de cada teste (CreateTopics).
func Kafka(t testing.TB) string {
	t.Helper()
	kafkaOnce.Do(func() { kafkaBroker, kafkaErr = startKafka(context.Background()) })
	if kafkaErr != nil {
		t.Fatalf("kittest: start kafka: %v", kafkaErr)
	}
	return kafkaBroker
}

// O Kafka anuncia um endereço aos clientes, e ele precisa ser o do host.
// Como a porta mapeada só se sabe depois de subir, a porta do host é
// escolhida antes e fixada no container.
func startKafka(ctx context.Context) (string, error) {
	port, err := freePort()
	if err != nil {
		return "", err
	}
	broker := "127.0.0.1:" + strconv.Itoa(port)
	_, err = testcontainers.Run(ctx, KafkaImage,
		testcontainers.WithExposedPorts("9092/tcp"),
		testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
			hc.PortBindings = network.PortMap{
				network.MustParsePort("9092/tcp"): {{HostIP: netip.MustParseAddr("127.0.0.1"), HostPort: strconv.Itoa(port)}},
			}
		}),
		testcontainers.WithEnv(map[string]string{
			"KAFKA_NODE_ID":                                  "1",
			"KAFKA_PROCESS_ROLES":                            "broker,controller",
			"KAFKA_LISTENERS":                                "PLAINTEXT://0.0.0.0:9092,CONTROLLER://0.0.0.0:9093",
			"KAFKA_ADVERTISED_LISTENERS":                     "PLAINTEXT://" + broker,
			"KAFKA_CONTROLLER_LISTENER_NAMES":                "CONTROLLER",
			"KAFKA_LISTENER_SECURITY_PROTOCOL_MAP":           "CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT",
			"KAFKA_CONTROLLER_QUORUM_VOTERS":                 "1@localhost:9093",
			"KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR":         "1",
			"KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR": "1",
			"KAFKA_TRANSACTION_STATE_LOG_MIN_ISR":            "1",
			"KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS":         "0",
			"KAFKA_AUTO_CREATE_TOPICS_ENABLE":                "false",
		}),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("9092/tcp").WithStartupTimeout(time.Minute)),
	)
	if err != nil {
		return "", err
	}
	// A porta abre antes do broker aceitar pedidos: espera os metadados.
	client, err := kgo.NewClient(kgo.SeedBrokers(broker))
	if err != nil {
		return "", err
	}
	defer client.Close()
	deadline := time.Now().Add(time.Minute)
	for {
		if _, err := kadm.NewClient(client).BrokerMetadata(ctx); err == nil {
			return broker, nil
		} else if time.Now().After(deadline) {
			return "", fmt.Errorf("kafka not ready: %w", err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// CreateTopics cria tópicos com uma partição.
func CreateTopics(t testing.TB, broker string, topics ...string) {
	t.Helper()
	client, err := kgo.NewClient(kgo.SeedBrokers(broker))
	if err != nil {
		t.Fatalf("kittest: kafka client: %v", err)
	}
	defer client.Close()
	resp, err := kadm.NewClient(client).CreateTopics(context.Background(), 1, 1, nil, topics...)
	if err != nil {
		t.Fatalf("kittest: create topics: %v", err)
	}
	if err := resp.Error(); err != nil {
		t.Fatalf("kittest: create topics: %v", err)
	}
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port, nil
}
