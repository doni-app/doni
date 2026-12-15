// Package config lê a configuração das variáveis de ambiente (ADR 0080),
// com o caarlos0/env.
//
// Cada serviço descreve a sua numa struct e embute a Base:
//
//	type Config struct {
//		config.Base
//		DatabaseURL  string   `env:"DATABASE_URL,required"`
//		KafkaBrokers []string `env:"KAFKA_BROKERS,required"`
//	}
//
//	cfg, err := config.Load[Config]()
//	// err: invalid configuration: DATABASE_URL (missing), PORT (invalid value)
//
// O erro lista todas as variáveis com problema de uma vez e nunca mostra o
// valor recebido, que pode ser um segredo.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"sort"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Base tem o que todo serviço lê.
type Base struct {
	Port     int        `env:"PORT"      envDefault:"8080"`
	LogLevel slog.Level `env:"LOG_LEVEL" envDefault:"info"` // debug, info, warn, error
}

// Error lista as variáveis com problema, sem os valores.
type Error struct {
	Problems []string
}

func (e *Error) Error() string {
	return "invalid configuration: " + strings.Join(e.Problems, ", ")
}

// Load lê T das variáveis de ambiente do processo.
func Load[T any]() (T, error) {
	return load[T](env.Options{})
}

// LoadFrom lê T de um mapa, em vez do ambiente. Para testes.
func LoadFrom[T any](environ map[string]string) (T, error) {
	return load[T](env.Options{Environment: environ})
}

func load[T any](opts env.Options) (T, error) {
	cfg, err := env.ParseAsWithOptions[T](opts)
	if err == nil {
		return cfg, nil
	}
	keys := envKeys(reflect.TypeFor[T]())
	var problems []string
	var agg env.AggregateError
	if !errors.As(err, &agg) {
		return cfg, &Error{Problems: []string{"unknown problem"}}
	}
	for _, e := range agg.Errors {
		problems = append(problems, describe(e, keys))
	}
	sort.Strings(problems)
	return cfg, &Error{Problems: problems}
}

func describe(err error, keys map[string]string) string {
	var notSet env.VarIsNotSetError
	var empty env.EmptyVarError
	var parse env.ParseError
	var noParser env.NoParserError
	switch {
	case errors.As(err, &notSet):
		return notSet.Key + " (missing)"
	case errors.As(err, &empty):
		return empty.Key + " (empty)"
	case errors.As(err, &parse):
		return keyOr(keys, parse.Name) + " (invalid value)"
	case errors.As(err, &noParser):
		return keyOr(keys, noParser.Name) + " (unsupported type)"
	}
	// Outros erros do env não trazem valores, mas por garantia só o tipo sai.
	return fmt.Sprintf("%T", err)
}

func keyOr(keys map[string]string, field string) string {
	if k, ok := keys[field]; ok {
		return k
	}
	return field
}

// envKeys mapeia o nome do campo para a variável (o ParseError só traz o
// campo), entrando nas structs embutidas como a Base.
func envKeys(t reflect.Type) map[string]string {
	keys := map[string]string{}
	var walk func(reflect.Type)
	walk = func(t reflect.Type) {
		for f := range t.Fields() {
			if tag, ok := f.Tag.Lookup("env"); ok {
				keys[f.Name] = strings.Split(tag, ",")[0]
				continue
			}
			if f.Type.Kind() == reflect.Struct {
				walk(f.Type)
			}
		}
	}
	if t.Kind() == reflect.Struct {
		walk(t)
	}
	return keys
}
