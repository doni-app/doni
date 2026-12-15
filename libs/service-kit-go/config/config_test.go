package config_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/config"
)

type serviceConfig struct {
	config.Base
	DatabaseURL  string   `env:"DATABASE_URL,required"`
	KafkaBrokers []string `env:"KAFKA_BROKERS,required"`
}

func TestLoad_UsesTheDefaultsOfTheBase(t *testing.T) {
	cfg, err := config.LoadFrom[serviceConfig](map[string]string{
		"DATABASE_URL":  "postgres://localhost/identity",
		"KAFKA_BROKERS": "a:9092,b:9092",
	})

	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, slog.LevelInfo, cfg.LogLevel)
	assert.Equal(t, []string{"a:9092", "b:9092"}, cfg.KafkaBrokers)
}

func TestLoad_ReadsTheBase(t *testing.T) {
	cfg, err := config.LoadFrom[serviceConfig](map[string]string{
		"PORT": "9000", "LOG_LEVEL": "debug",
		"DATABASE_URL": "x", "KAFKA_BROKERS": "a:9092",
	})

	require.NoError(t, err)
	assert.Equal(t, 9000, cfg.Port)
	assert.Equal(t, slog.LevelDebug, cfg.LogLevel)
}

func TestLoad_ListsEveryProblemWithoutTheValues(t *testing.T) {
	_, err := config.LoadFrom[serviceConfig](map[string]string{
		"PORT":      "s3cr3t-not-a-port",
		"LOG_LEVEL": "loud",
	})

	var cerr *config.Error
	require.ErrorAs(t, err, &cerr)
	assert.Equal(t, []string{
		"DATABASE_URL (missing)",
		"KAFKA_BROKERS (missing)",
		"LOG_LEVEL (invalid value)",
		"PORT (invalid value)",
	}, cerr.Problems)
	assert.NotContains(t, err.Error(), "s3cr3t")
	assert.NotContains(t, err.Error(), "loud")
}
