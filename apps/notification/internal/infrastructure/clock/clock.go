// Package clock é o relógio de verdade, o adaptador da porta Clock.
package clock

import "time"

// System dá a hora do sistema, em UTC.
type System struct{}

// Now devolve a hora atual.
func (System) Now() time.Time { return time.Now().UTC() }
