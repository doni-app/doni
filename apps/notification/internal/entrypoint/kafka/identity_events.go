// Package kafka liga os eventos dos outros contextos aos casos de uso
// (ADR 0078). O consumidor do kit cuida da inbox, das tentativas e da DLQ;
// aqui fica só a tradução de cada evento para o Input do caso de uso, a
// camada anticorrupção do mapa de contextos.
package kafka

import (
	"context"
	"fmt"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
	"github.com/doni-app/doni/libs/service-kit-go/consumer"
	"github.com/doni-app/doni/libs/service-kit-go/id"
	"github.com/doni-app/doni/libs/service-kit-go/usecase"

	"github.com/doni-app/doni/apps/notification/internal/application/command"
)

// IdentityTopic é o tópico que o notification escuta do identity.
const IdentityTopic = "doni.identity.v1"

// UseCases são os casos de uso que os eventos disparam.
type UseCases struct {
	CreateWelcome usecase.UseCase[command.CreateWelcomeInput, command.CreateWelcomeOutput]
}

// Handlers devolve um handler por ce_type, o nome completo da mensagem no
// .proto (ADR 0053). Um tipo sem handler é ignorado pelo consumidor.
func Handlers(uc UseCases) map[string]consumer.Handler {
	return map[string]consumer.Handler{
		typeOf(&identityv1.UserRegistered{}): userRegistered(uc.CreateWelcome),
	}
}

// userRegistered cria a boas-vindas de quem acabou de se cadastrar.
func userRegistered(createWelcome usecase.UseCase[command.CreateWelcomeInput, command.CreateWelcomeOutput]) consumer.Handler {
	return func(ctx context.Context, m consumer.Message) error {
		var e identityv1.UserRegistered
		if err := consumer.Decode(m, &e); err != nil {
			return err
		}
		userID, err := id.ParseUserID(e.GetUserId())
		if err != nil {
			// Repetir não conserta um evento com o user_id errado: vai para a DLQ.
			return consumer.Permanent(fmt.Errorf("UserRegistered %s: %w", m.ID, err))
		}
		// O ctx traz a transação da inbox: a notificação e o registro do
		// evento são gravados juntos, ou nenhum dos dois.
		_, err = createWelcome.Execute(ctx, command.CreateWelcomeInput{UserID: userID})
		return err
	}
}
