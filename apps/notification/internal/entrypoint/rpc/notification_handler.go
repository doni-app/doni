// Package rpc liga o NotificationService (ConnectRPC) aos casos de uso
// (ADR 0046). Traduz o pedido em Input e o Output em resposta; não tem
// regra. (O nome não é "connect" para não brigar com o pacote do connect-go.)
package rpc

import (
	"context"

	"connectrpc.com/connect/v2"
	"google.golang.org/protobuf/types/known/timestamppb"

	notificationv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1"
	"github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1/notificationv1connect"
	"github.com/doni-app/doni/libs/service-kit-go/auth"
	"github.com/doni-app/doni/libs/service-kit-go/page"
	"github.com/doni-app/doni/libs/service-kit-go/usecase"

	"github.com/doni-app/doni/apps/notification/internal/application/port"
	"github.com/doni-app/doni/apps/notification/internal/application/query"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
)

// UseCases são os casos de uso que o handler chama.
type UseCases struct {
	ListMyNotifications usecase.UseCase[query.ListMyNotificationsInput, query.ListMyNotificationsOutput]
}

// NotificationHandler atende o NotificationService.
type NotificationHandler struct {
	notificationv1connect.UnimplementedNotificationServiceHandler
	uc UseCases
}

// NewNotificationHandler cria o handler.
func NewNotificationHandler(uc UseCases) *NotificationHandler {
	return &NotificationHandler{uc: uc}
}

// cursor é o que vai dentro do page_token (ADR 0096): o id do último item.
type cursor struct {
	LastID notification.ID `json:"last_id"`
}

// ListMyNotifications lista as notificações de quem está logado.
func (h *NotificationHandler) ListMyNotifications(ctx context.Context, req *notificationv1.ListMyNotificationsRequest) (*notificationv1.ListMyNotificationsResponse, error) {
	user, err := auth.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	in := query.ListMyNotificationsInput{UserID: user.ID, Size: page.Size(req.GetPageSize())}
	var after cursor
	hasAfter, err := page.DecodeToken(req.GetPageToken(), &after)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, page.CodeTokenInvalid)
	}
	if hasAfter {
		in.After = &after.LastID
	}

	out, err := h.uc.ListMyNotifications.Execute(ctx, in)
	if err != nil {
		return nil, err
	}

	var next *cursor
	if out.Next != nil {
		next = &cursor{LastID: *out.Next}
	}
	token, err := page.EncodeToken(next)
	if err != nil {
		return nil, err
	}
	res := &notificationv1.ListMyNotificationsResponse{NextPageToken: token}
	for _, v := range out.Items {
		res.Notifications = append(res.Notifications, toProto(v))
	}
	return res, nil
}

func toProto(v port.NotificationView) *notificationv1.Notification {
	return &notificationv1.Notification{
		Id:        v.ID.String(),
		Kind:      kinds[v.Kind],
		Status:    statuses[v.Status],
		CreatedAt: timestamppb.New(v.CreatedAt),
	}
}

// Um Kind ou Status sem par aqui sai como UNSPECIFIED. O teste confere que
// todos os do domínio têm par.
var (
	kinds = map[notification.Kind]notificationv1.NotificationKind{
		notification.KindWelcome: notificationv1.NotificationKind_NOTIFICATION_KIND_WELCOME,
	}
	statuses = map[notification.Status]notificationv1.NotificationStatus{
		notification.StatusPending: notificationv1.NotificationStatus_NOTIFICATION_STATUS_PENDING,
		notification.StatusSent:    notificationv1.NotificationStatus_NOTIFICATION_STATUS_SENT,
		notification.StatusFailed:  notificationv1.NotificationStatus_NOTIFICATION_STATUS_FAILED,
	}
)
