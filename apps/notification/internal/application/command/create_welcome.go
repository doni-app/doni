// Package command tem os casos de uso que mudam o estado (ADR 0047).
package command

import (
	"context"
	"errors"

	"github.com/doni-app/doni/apps/notification/internal/application/port"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/libs/service-kit-go/id"
)

// CreateWelcomeInput é a pessoa que acabou de se cadastrar.
type CreateWelcomeInput struct {
	UserID id.UserID
}

// CreateWelcomeOutput diz se a notificação foi criada agora.
type CreateWelcomeOutput struct {
	// Created é false quando a pessoa já tinha a boas-vindas.
	Created bool
}

// CreateWelcome cria a notificação de boas-vindas, pendente. Chamado pelo
// consumidor do UserRegistered.
type CreateWelcome struct {
	Notifications port.NotificationRepository
	Clock         port.Clock
}

// Execute cria a boas-vindas. Se a pessoa já tem uma, não faz nada: o mesmo
// cadastro pode chegar de novo (o seed rodando outra vez, por exemplo).
func (c CreateWelcome) Execute(ctx context.Context, in CreateWelcomeInput) (CreateWelcomeOutput, error) {
	n := notification.NewWelcome(in.UserID, c.Clock.Now())
	err := c.Notifications.Save(ctx, n)
	if errors.Is(err, notification.ErrWelcomeAlreadyExists) {
		return CreateWelcomeOutput{Created: false}, nil
	}
	if err != nil {
		return CreateWelcomeOutput{}, err
	}
	return CreateWelcomeOutput{Created: true}, nil
}
