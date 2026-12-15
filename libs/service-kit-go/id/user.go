package id

import "fmt"

// UserID é o id de um usuário: o sub do Zitadel, um número em texto como
// "345377791925026818", e não um UUIDv7 (ADR 0095). Vem do token pelo
// pacote auth; de outros lugares (eventos, banco), use ParseUserID.
type UserID struct {
	value string
}

// ParseUserID aceita só dígitos, de 1 a 64 (o mesmo que o contrato confere).
func ParseUserID(s string) (UserID, error) {
	if len(s) == 0 || len(s) > 64 {
		return UserID{}, invalidUser()
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return UserID{}, invalidUser()
		}
	}
	return UserID{value: s}, nil
}

// MustParseUserID é o ParseUserID que entra em pânico. Só para testes e constantes.
func MustParseUserID(s string) UserID {
	u, err := ParseUserID(s)
	if err != nil {
		panic(err)
	}
	return u
}

// String devolve o valor, para gravar no banco e pôr nos contratos.
func (u UserID) String() string { return u.value }

// IsZero diz se o id é o valor zero (nunca foi lido).
func (u UserID) IsZero() bool { return u.value == "" }

// MarshalText faz o id sair como texto em JSON e nos logs.
func (u UserID) MarshalText() ([]byte, error) { return []byte(u.value), nil }

// UnmarshalText lê o id de JSON com as mesmas regras do ParseUserID.
func (u *UserID) UnmarshalText(b []byte) error {
	parsed, err := ParseUserID(string(b))
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}

func invalidUser() error {
	return fmt.Errorf("%w: expected a Zitadel subject for UserID", ErrInvalid)
}
