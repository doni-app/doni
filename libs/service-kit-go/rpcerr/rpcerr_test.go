package rpcerr_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
	"github.com/doni-app/doni/libs/service-kit-go/rpcerr"
)

var (
	errCampaignNotFound = domainerr.NotFound("CAMPAIGN_NOT_FOUND")
	errCampaignNotDraft = domainerr.Rule("CAMPAIGN_NOT_DRAFT")
	errNotOrganizer     = domainerr.PermissionDenied("NOT_ORGANIZER")
)

func call(t *testing.T, returned error) (*connect.Error, string) {
	t.Helper()
	logs := &bytes.Buffer{}
	interceptor := rpcerr.ErrorInterceptor(slog.New(slog.NewJSONHandler(logs, nil)))
	next := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return nil, returned
	})

	_, err := interceptor.WrapUnary(next)(context.Background(), connect.NewRequest(&emptypb.Empty{}))

	ce := new(connect.Error)
	require.ErrorAs(t, err, &ce)
	return ce, logs.String()
}

func TestErrorInterceptor_DomainErrorsBecomeTheirCodeWithTheStableMessage(t *testing.T) {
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

func TestErrorInterceptor_UnexpectedErrorBecomesInternalWithoutDetails(t *testing.T) {
	ce, logs := call(t, errors.New(`insert into profiles: email "ana@x.com" duplicated`))

	assert.Equal(t, connect.CodeInternal, ce.Code())
	assert.Equal(t, "internal error", ce.Message())
	assert.Contains(t, logs, "unexpected error in RPC")
}

func TestErrorInterceptor_KeepsConnectErrors(t *testing.T) {
	ce, _ := call(t, connect.NewError(connect.CodeUnauthenticated, errors.New("missing token")))

	assert.Equal(t, connect.CodeUnauthenticated, ce.Code())
	assert.Equal(t, "missing token", ce.Message())
}

func TestErrorInterceptor_ContextErrorsKeepTheirMeaning(t *testing.T) {
	ce, logs := call(t, fmt.Errorf("query: %w", context.Canceled))
	assert.Equal(t, connect.CodeCanceled, ce.Code())
	assert.Empty(t, logs)

	ce, _ = call(t, context.DeadlineExceeded)
	assert.Equal(t, connect.CodeDeadlineExceeded, ce.Code())
}

func TestErrorInterceptor_PassesSuccessThrough(t *testing.T) {
	interceptor := rpcerr.ErrorInterceptor(nil)
	want := connect.NewResponse(&emptypb.Empty{})
	next := connect.UnaryFunc(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return want, nil
	})

	got, err := interceptor.WrapUnary(next)(context.Background(), connect.NewRequest(&emptypb.Empty{}))

	require.NoError(t, err)
	assert.Same(t, want, got)
}
