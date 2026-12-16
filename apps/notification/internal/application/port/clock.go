package port

import "time"

// Clock dá a hora. Nos testes, uma hora fixa.
type Clock interface {
	Now() time.Time
}
