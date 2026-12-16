// Package page é a paginação por cursor das listas (ADR 0096).
//
//	pedido:   page_size (0 = 20, no máximo 50), page_token (vazio na 1ª página)
//	resposta: itens, next_page_token (vazio = acabou)
//
// O caso de uso trabalha com o cursor tipado (por exemplo, o id do último
// item). O entrypoint troca o cursor pelo token opaco do contrato:
//
//	var after cursor
//	hasAfter, err := page.DecodeToken(req.GetPageToken(), &after)
//	if err != nil {
//		return nil, connect.NewError(connect.CodeInvalidArgument, page.CodeTokenInvalid)
//	}
//	…
//	next, err := page.EncodeToken(out.Next) // nil → ""
//
// O repositório busca Size+1 linhas, e Trim diz se há próxima página.
package page

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

// Tamanhos de página (ADR 0096).
const (
	DefaultSize = 20
	MaxSize     = 50
)

// CodeTokenInvalid é a mensagem do invalid_argument para um token que não decodifica.
const CodeTokenInvalid = "PAGE_TOKEN_INVALID"

// ErrTokenInvalid diz que o page_token não decodifica.
var ErrTokenInvalid = errors.New("page: invalid page token")

// Size devolve o tamanho da página pedido: 0 (ou negativo) vira DefaultSize,
// e acima de MaxSize vira MaxSize. O protovalidate já recusa acima de 50;
// isto é a segunda linha de defesa.
func Size(requested int32) int {
	switch {
	case requested <= 0:
		return DefaultSize
	case requested > MaxSize:
		return MaxSize
	}
	return int(requested)
}

// Trim corta a linha a mais que o repositório buscou. Devolve os itens da
// página e se há uma próxima.
func Trim[T any](rows []T, size int) ([]T, bool) {
	if len(rows) > size {
		return rows[:size], true
	}
	return rows, false
}

// EncodeToken transforma o cursor no token opaco. Um cursor nil (ponteiro
// ou interface) vira "", que quer dizer "não há próxima página".
func EncodeToken(cursor any) (string, error) {
	if cursor == nil {
		return "", nil
	}
	if v := reflect.ValueOf(cursor); v.Kind() == reflect.Pointer && v.IsNil() {
		return "", nil
	}
	b, err := json.Marshal(cursor)
	if err != nil {
		return "", fmt.Errorf("page: encode token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// DecodeToken lê o token em into. Um token vazio não muda into e devolve
// false: é a primeira página.
func DecodeToken(token string, into any) (bool, error) {
	if token == "" {
		return false, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return false, ErrTokenInvalid
	}
	if err := json.Unmarshal(b, into); err != nil {
		return false, ErrTokenInvalid
	}
	return true, nil
}
