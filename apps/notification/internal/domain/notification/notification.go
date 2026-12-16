// Package notification é o agregado Notification (ADRs 0045 e 0054): um
// aviso para uma pessoa, que nasce pendente e depois é enviado ou falha.
//
//	NewWelcome ──▶ pending ──MarkSent──▶ sent
//	                  └─────MarkFailed─▶ failed
//
// Não guarda dados pessoais, só o user_id (ADR 0049). O texto que a pessoa
// lê sai do Kind, no app ou no canal de envio.
package notification

import (
	"time"
	"uuid"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

type tag struct{}

// ID é o id de uma notificação (UUIDv7, ADR 0051).
type ID = id.ID[tag]

// ParseID lê um id que veio de fora (um token de página, por exemplo).
func ParseID(s string) (ID, error) { return id.Parse[tag](s) }

// IDFromUUID converte o valor lido do banco.
func IDFromUUID(u uuid.UUID) (ID, error) { return id.FromUUID[tag](u) }

// Kind é o assunto da notificação.
type Kind string

// Assuntos. Um novo precisa entrar também no CHECK da tabela e no enum do contrato.
const (
	KindWelcome Kind = "welcome"
)

// Status é a situação do envio.
type Status string

// Situações.
const (
	StatusPending Status = "pending"
	StatusSent    Status = "sent"
	StatusFailed  Status = "failed"
)

// Erros de domínio (ADR 0056).
var (
	// ErrWelcomeAlreadyExists: cada pessoa recebe uma boas-vindas só.
	ErrWelcomeAlreadyExists = domainerr.Rule("WELCOME_ALREADY_EXISTS")
	// ErrNotPending: só uma notificação pendente pode ser enviada ou falhar.
	ErrNotPending = domainerr.Rule("NOTIFICATION_NOT_PENDING")
)

// Notification é o agregado. Os campos são privados: muda só pelos métodos.
type Notification struct {
	id        ID
	userID    id.UserID
	kind      Kind
	status    Status
	createdAt time.Time
	updatedAt time.Time
	isNew     bool
}

// NewWelcome cria a boas-vindas de quem acabou de se cadastrar.
func NewWelcome(userID id.UserID, now time.Time) *Notification {
	return &Notification{
		id:        id.New[tag](),
		userID:    userID,
		kind:      KindWelcome,
		status:    StatusPending,
		createdAt: now,
		updatedAt: now,
		isNew:     true,
	}
}

// Snapshot é o estado gravado no banco.
type Snapshot struct {
	ID        ID
	UserID    id.UserID
	Kind      Kind
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Rehydrate monta a notificação a partir do banco, sem conferir regras.
// Só o repositório usa (ADR 0054).
func Rehydrate(s Snapshot) *Notification {
	return &Notification{
		id: s.ID, userID: s.UserID, kind: s.Kind, status: s.Status,
		createdAt: s.CreatedAt, updatedAt: s.UpdatedAt,
	}
}

// MarkSent registra que algum canal entregou a notificação.
func (n *Notification) MarkSent(now time.Time) error { return n.finish(StatusSent, now) }

// MarkFailed registra que nenhum canal conseguiu entregar.
func (n *Notification) MarkFailed(now time.Time) error { return n.finish(StatusFailed, now) }

func (n *Notification) finish(to Status, now time.Time) error {
	if n.status != StatusPending {
		return ErrNotPending
	}
	n.status = to
	n.updatedAt = now
	return nil
}

// ID devolve o id.
func (n *Notification) ID() ID { return n.id }

// Status devolve a situação do envio.
func (n *Notification) Status() Status { return n.status }

// IsNew diz se a notificação ainda não foi gravada. O repositório usa para
// escolher entre inserir e atualizar.
func (n *Notification) IsNew() bool { return n.isNew }

// Snapshot devolve o estado para o repositório gravar.
func (n *Notification) Snapshot() Snapshot {
	return Snapshot{
		ID: n.id, UserID: n.userID, Kind: n.kind, Status: n.status,
		CreatedAt: n.createdAt, UpdatedAt: n.updatedAt,
	}
}
