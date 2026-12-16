package rpc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	notificationv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1"
	"github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1/notificationv1connect"
	"github.com/doni-app/doni/libs/service-kit-go/id"
	"github.com/doni-app/doni/libs/service-kit-go/kittest"
	"github.com/doni-app/doni/libs/service-kit-go/page"
	"github.com/doni-app/doni/libs/service-kit-go/server"

	"github.com/doni-app/doni/apps/notification/internal/application/fake"
	"github.com/doni-app/doni/apps/notification/internal/application/query"
	"github.com/doni-app/doni/apps/notification/internal/domain/notification"
	"github.com/doni-app/doni/apps/notification/internal/entrypoint/rpc"
)

const ana = "345377791925026818"

var t0 = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

type fixture struct {
	client notificationv1connect.NotificationServiceClient
	issuer *kittest.Issuer
}

// start sobe o servidor do kit sem rede (C3), com o leitor em memória.
func start(t *testing.T, existing ...*notification.Notification) fixture {
	t.Helper()
	issuer := kittest.NewIssuer(t)
	handler := rpc.NewNotificationHandler(rpc.UseCases{
		ListMyNotifications: query.ListMyNotifications{Notifications: fake.NewNotifications(existing...)},
	})
	srv, err := server.New(t.Context(), server.Options{
		Service: "notification",
		Auth:    issuer.AuthOptions(),
		Register: func(s *connect.Server) {
			notificationv1connect.RegisterNotificationServiceHandler(s, handler)
		},
	})
	require.NoError(t, err)
	return fixture{client: notificationv1connect.NewNotificationServiceClient(srv.Client()), issuer: issuer}
}

func (f fixture) as(t *testing.T, sub string) context.Context {
	t.Helper()
	return kittest.WithToken(t.Context(), f.issuer.Token(t, sub))
}

func welcomes(n int) []*notification.Notification {
	var out []*notification.Notification
	for i := range n {
		// O fake não tem o índice único, só a regra do Save; aqui vão direto.
		out = append(out, notification.NewWelcome(id.MustParseUserID(ana), t0.Add(time.Duration(i)*time.Minute)))
	}
	return out
}

func TestListMyNotifications_PagesWithTheToken(t *testing.T) {
	created := welcomes(3)
	f := start(t, created...)

	first, err := f.client.ListMyNotifications(f.as(t, ana), &notificationv1.ListMyNotificationsRequest{PageSize: 2})
	require.NoError(t, err)
	require.NotEmpty(t, first.GetNextPageToken())
	second, err := f.client.ListMyNotifications(f.as(t, ana), &notificationv1.ListMyNotificationsRequest{
		PageSize: 2, PageToken: first.GetNextPageToken(),
	})
	require.NoError(t, err)

	var got []string
	for _, n := range append(first.GetNotifications(), second.GetNotifications()...) {
		got = append(got, n.GetId())
	}
	assert.Equal(t, []string{created[2].ID().String(), created[1].ID().String(), created[0].ID().String()}, got)
	assert.Empty(t, second.GetNextPageToken(), "acabou")

	n := first.GetNotifications()[0]
	assert.Equal(t, notificationv1.NotificationKind_NOTIFICATION_KIND_WELCOME, n.GetKind())
	assert.Equal(t, notificationv1.NotificationStatus_NOTIFICATION_STATUS_PENDING, n.GetStatus())
	assert.True(t, t0.Add(2*time.Minute).Equal(n.GetCreatedAt().AsTime()))
}

func TestListMyNotifications_OnlyMine(t *testing.T) {
	f := start(t, welcomes(2)...)

	res, err := f.client.ListMyNotifications(f.as(t, "1"), &notificationv1.ListMyNotificationsRequest{})

	require.NoError(t, err)
	assert.Empty(t, res.GetNotifications())
	assert.Empty(t, res.GetNextPageToken())
}

func TestListMyNotifications_RejectsBadRequests(t *testing.T) {
	f := start(t)

	_, err := f.client.ListMyNotifications(t.Context(), &notificationv1.ListMyNotificationsRequest{})
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err), "sem token")

	_, err = f.client.ListMyNotifications(f.as(t, ana), &notificationv1.ListMyNotificationsRequest{PageSize: 51})
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), "page_size acima de 50")

	_, err = f.client.ListMyNotifications(f.as(t, ana), &notificationv1.ListMyNotificationsRequest{PageToken: "lixo!"})
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), "token que não decodifica")
	ce, ok := errors.AsType[*connect.Error](err)
	require.True(t, ok)
	assert.Equal(t, page.CodeTokenInvalid, ce.Message())
}

func TestEveryDomainValueHasAProtoValue(t *testing.T) {
	// Um Kind ou Status novo no domínio sem par no handler sairia como UNSPECIFIED.
	created := notification.NewWelcome(id.MustParseUserID(ana), t0)
	sent := notification.NewWelcome(id.MustParseUserID(ana), t0)
	require.NoError(t, sent.MarkSent(t0))
	failed := notification.NewWelcome(id.MustParseUserID(ana), t0)
	require.NoError(t, failed.MarkFailed(t0))
	f := start(t, created, sent, failed)

	res, err := f.client.ListMyNotifications(f.as(t, ana), &notificationv1.ListMyNotificationsRequest{})

	require.NoError(t, err)
	for _, n := range res.GetNotifications() {
		assert.NotEqual(t, notificationv1.NotificationKind_NOTIFICATION_KIND_UNSPECIFIED, n.GetKind())
		assert.NotEqual(t, notificationv1.NotificationStatus_NOTIFICATION_STATUS_UNSPECIFIED, n.GetStatus())
	}
	assert.Len(t, res.GetNotifications(), 3)
}
