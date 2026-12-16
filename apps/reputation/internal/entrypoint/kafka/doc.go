// Package kafka liga os eventos de outros serviços aos casos de uso do
// reputation (ADR 0078): um handler por ce_type, e o consumidor do kit cuida da
// inbox, das tentativas e da DLQ. Skill add-event-consumer.
package kafka
