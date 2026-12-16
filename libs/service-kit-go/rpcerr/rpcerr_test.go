package rpcerr_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
	"github.com/doni-app/doni/libs/service-kit-go/rpcerr"
)

var (
	errCampaignNotFound = domainerr.NotFound("CAMPAIGN_NOT_FOUND")
	errCampaignNotDraft = domainerr.Rule("CAMPAIGN_NOT_DRAFT")
	errNotOrganizer     = domainerr.PermissionDenied("NOT_ORGANIZER")
)

var spec = connect.Spec{Procedure: "/doni.campaign.v1.CampaignService/PublishCampaign"}

// run passa pelo interceptor um handler que devolve o erro dado.
func run(logger *slog.Logger, returned error) error {
	next := func(context.Context, connect.Spec, connect.ServerStream) error { return returned }
	return rpcerr.ServerInterceptor(logger)(next)(context.Background(), spec, nil)
}

func call(t *testing.T, returned error) (*connect.Error, string) {
	t.Helper()
	logs := &bytes.Buffer{}

	err := run(slog.New(slog.NewJSONHandler(logs, nil)), returned)

	ce, ok := errors.AsType[*connect.Error](err)
	require.True(t, ok, "esperava um *connect.Error, veio %v", err)
	return ce, logs.String()
}

func TestServerInterceptor_DomainErrorsBecomeTheirCodeWithTheStableMessage(t *testing.T) {
	cases := []struct {
		err      error
		sentinel error
		code     connect.Code
		msg      string
	}{
		{errCampaignNotFound, errCampaignNotFound, connect.CodeNotFound, "CAMPAIGN_NOT_FOUND"},
		{fmt.Errorf("publish: %w", errCampaignNotDraft), errCampaignNotDraft, connect.CodeFailedPrecondition, "CAMPAIGN_NOT_DRAFT"},
		{errNotOrganizer, errNotOrganizer, connect.CodePermissionDenied, "NOT_ORGANIZER"},
	}
	for _, c := range cases {
		ce, logs := call(t, c.err)

		assert.Equal(t, c.code, ce.Code())
		assert.Equal(t, c.msg, ce.Message())
		assert.ErrorIs(t, ce, c.sentinel)
		assert.Empty(t, logs, "erro de domínio não é log de erro")
	}
}

func TestServerInterceptor_UnexpectedErrorBecomesInternalWithoutDetails(t *testing.T) {
	ce, logs := call(t, errors.New(`insert into profiles: email "ana@x.com" duplicated`))

	assert.Equal(t, connect.CodeInternal, ce.Code())
	assert.Equal(t, "internal error", ce.Message())
	assert.Contains(t, logs, "unexpected error in RPC")
	assert.Contains(t, logs, spec.Procedure)
}

func TestServerInterceptor_KeepsLocalConnectErrors(t *testing.T) {
	ce, _ := call(t, connect.NewError(connect.CodeUnauthenticated, "missing token"))

	assert.Equal(t, connect.CodeUnauthenticated, ce.Code())
	assert.Equal(t, "missing token", ce.Message())
}

func TestServerInterceptor_ErrorsFromAnotherServiceBecomeInternal(t *testing.T) {
	remote := connect.NewError(connect.CodeNotFound, "PROFILE_NOT_FOUND").WithRemote()

	ce, logs := call(t, fmt.Errorf("get organizer: %w", remote))

	assert.Equal(t, connect.CodeInternal, ce.Code())
	assert.Equal(t, "internal error", ce.Message())
	assert.Contains(t, logs, "unexpected error in RPC")
}

func TestServerInterceptor_ContextErrorsKeepTheirMeaning(t *testing.T) {
	ce, logs := call(t, fmt.Errorf("query: %w", context.Canceled))
	assert.Equal(t, connect.CodeCanceled, ce.Code())
	assert.Empty(t, logs)

	ce, _ = call(t, context.DeadlineExceeded)
	assert.Equal(t, connect.CodeDeadlineExceeded, ce.Code())
}

func TestServerInterceptor_PassesSuccessThrough(t *testing.T) {
	require.NoError(t, run(nil, nil))
}
