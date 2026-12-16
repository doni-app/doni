// Package postgres tem os adapters das portas do beneficiary no Postgres
// (ADR 0022): um <coisa>_repository.go ou <coisa>_reader.go por porta.
//
// O schema.sql deste pacote é o estado desejado do banco. Na primeira
// consulta entram o sqlc.yaml, as consultas em queries/ e o target
// db:generate, como no apps/notification.
package postgres
