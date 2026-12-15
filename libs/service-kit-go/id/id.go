// Package id tem os ids tipados com UUIDv7 (ADR 0051).
//
// Cada agregado tem o seu tipo de id, para o compilador não deixar passar
// um id de campanha onde se espera um de doação. Um tipo vazio serve de
// etiqueta:
//
//	type donation struct{}
//	type DonationID = id.ID[donation]
//
//	d := id.New[donation]()                 // novo, ordenado pelo tempo
//	d, err := id.Parse[donation](req.Id)    // vindo de fora
//
// DonationID e CampaignID são tipos diferentes: trocar um pelo outro não
// compila. O UUIDv7 vem do pacote uuid da biblioteca padrão (Go 1.27), que
// garante ordem crescente mesmo dentro do mesmo milissegundo.
package id

import (
	"errors"
	"fmt"
	"reflect"
	"uuid"
)

// ErrInvalid é devolvido (embrulhado) quando o texto não é um UUIDv7.
// A mensagem diz o tipo do id, nunca o valor recebido.
var ErrInvalid = errors.New("invalid id")

// ID é o id de um agregado. T é só a etiqueta que separa os tipos.
// O valor zero não é um id válido: confira com IsZero.
type ID[T any] struct {
	value uuid.UUID
}

// New gera um id novo (UUIDv7).
func New[T any]() ID[T] {
	return ID[T]{value: uuid.NewV7()}
}

// Parse aceita só a forma canônica (36 caracteres com hífens), com letras
// maiúsculas ou minúsculas, e só a versão 7.
func Parse[T any](s string) (ID[T], error) {
	if len(s) != 36 {
		return ID[T]{}, invalid[T]()
	}
	u, err := uuid.Parse(s)
	if err != nil || !isV7(u) {
		return ID[T]{}, invalid[T]()
	}
	return ID[T]{value: u}, nil
}

// MustParse é o Parse que entra em pânico. Só para testes e constantes.
func MustParse[T any](s string) ID[T] {
	i, err := Parse[T](s)
	if err != nil {
		panic(err)
	}
	return i
}

// FromUUID converte o valor lido do banco. Também confere a versão.
func FromUUID[T any](u uuid.UUID) (ID[T], error) {
	if !isV7(u) {
		return ID[T]{}, invalid[T]()
	}
	return ID[T]{value: u}, nil
}

// String devolve a forma canônica, em minúsculas.
func (i ID[T]) String() string { return i.value.String() }

// UUID devolve o valor para gravar no banco.
func (i ID[T]) UUID() uuid.UUID { return i.value }

// IsZero diz se o id é o valor zero (nunca foi gerado nem lido).
func (i ID[T]) IsZero() bool { return i.value == uuid.Nil() }

// MarshalText faz o id sair como texto em JSON e nos logs.
func (i ID[T]) MarshalText() ([]byte, error) { return i.value.MarshalText() }

// UnmarshalText lê o id de JSON com as mesmas regras do Parse.
func (i *ID[T]) UnmarshalText(b []byte) error {
	parsed, err := Parse[T](string(b))
	if err != nil {
		return err
	}
	*i = parsed
	return nil
}

// isV7 confere a versão (4 bits altos do byte 6) e a variante RFC 9562
// (2 bits altos do byte 8).
func isV7(u uuid.UUID) bool {
	return u[6]>>4 == 7 && u[8]>>6 == 0b10
}

func invalid[T any]() error {
	return fmt.Errorf("%w: expected a UUIDv7 for %s", ErrInvalid, reflect.TypeFor[T]().Name())
}
