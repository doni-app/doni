// Package query tem os casos de uso do beneficiary que só leem (ADR 0047), por
// uma porta de leitura (…Reader) que devolve views, e não agregados. Lista
// é paginada por cursor (ADR 0096). Skill add-use-case-go.
package query
