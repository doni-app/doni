// Confere, no Go, as mesmas regras que o teste do TS confere (ADR 0074).
package contracts_test

import (
	"errors"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/doni-app/doni/libs/contracts/gen/go/doni/identity/v1"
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

func TestUserRegistered_UsesStandardRuleIDs(t *testing.T) {
	err := protovalidate.Validate(&identityv1.UserRegistered{UserId: "abc"})

	var verr *protovalidate.ValidationError
	require.True(t, errors.As(err, &verr))
	ids := make([]string, 0, len(verr.Violations))
	for _, v := range verr.Violations {
		ids = append(ids, v.Proto.GetRuleId())
	}
	require.Equal(t, []string{"string.uuid", "required"}, ids)
}

func TestUserRegistered_AcceptsValidEvent(t *testing.T) {
	event := &identityv1.UserRegistered{
		UserId:     "01938a4e-7c2b-7d4e-9f10-2b3c4d5e6f70",
		OccurredAt: timestamppb.Now(),
	}
	require.NoError(t, protovalidate.Validate(event))
}
