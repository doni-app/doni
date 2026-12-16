// Confere, no Go, as mesmas regras que o teste do TS confere (ADR 0074).
package contracts_test

import (
	"errors"
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
	notificationv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/notification/v1"
)

func TestUpdateProfileRequest_RejectsShortNameWithMessageInPortuguese(t *testing.T) {
	err := protovalidate.Validate(&identityv1.UpdateProfileRequest{DisplayName: "A"})

	var verr *protovalidate.ValidationError
	require.True(t, errors.As(err, &verr))
	require.Len(t, verr.Violations, 1)
	require.Equal(t, "profile.display_name.size", verr.Violations[0].Proto.GetRuleId())
	require.Equal(t, "O nome precisa ter entre 2 e 80 letras.", verr.Violations[0].Proto.GetMessage())
}

func TestUpdateProfileRequest_CountsLettersNotBytes(t *testing.T) {
	require.NoError(t, protovalidate.Validate(&identityv1.UpdateProfileRequest{DisplayName: "Zé"}))
}

func TestRegisterAccountRequest_UsesTheSameNameRule(t *testing.T) {
	err := protovalidate.Validate(&identityv1.RegisterAccountRequest{DisplayName: "A"})

	var verr *protovalidate.ValidationError
	require.True(t, errors.As(err, &verr))
	require.Len(t, verr.Violations, 1)
	require.Equal(t, "profile.display_name.size", verr.Violations[0].Proto.GetRuleId())
}

func TestUserRegistered_RejectsTooLongUserID(t *testing.T) {
	long := strings.Repeat("1", 65)
	err := protovalidate.Validate(&identityv1.UserRegistered{UserId: long, OccurredAt: timestamppb.Now()})

	var verr *protovalidate.ValidationError
	require.True(t, errors.As(err, &verr))
	require.Equal(t, "string.max_len", verr.Violations[0].Proto.GetRuleId())
}

func TestUserRegistered_UsesStandardRuleIDs(t *testing.T) {
	err := protovalidate.Validate(&identityv1.UserRegistered{UserId: "abc"})

	var verr *protovalidate.ValidationError
	require.True(t, errors.As(err, &verr))
	ids := make([]string, 0, len(verr.Violations))
	for _, v := range verr.Violations {
		ids = append(ids, v.Proto.GetRuleId())
	}
	require.Equal(t, []string{"string.pattern", "required"}, ids)
}

func TestUserRegistered_AcceptsValidEvent(t *testing.T) {
	event := &identityv1.UserRegistered{
		UserId:     "345377791925026818", // o `sub` do Zitadel (ADR 0095)
		OccurredAt: timestamppb.Now(),
	}
	require.NoError(t, protovalidate.Validate(event))
}

func TestListMyNotificationsRequest_LimitsThePageSize(t *testing.T) {
	require.NoError(t, protovalidate.Validate(&notificationv1.ListMyNotificationsRequest{PageSize: 0}))
	require.NoError(t, protovalidate.Validate(&notificationv1.ListMyNotificationsRequest{PageSize: 50}))

	err := protovalidate.Validate(&notificationv1.ListMyNotificationsRequest{PageSize: 51})

	var verr *protovalidate.ValidationError
	require.True(t, errors.As(err, &verr))
	require.Equal(t, "int32.gte_lte", verr.Violations[0].Proto.GetRuleId())
}
