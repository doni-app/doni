package id_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/id"
)

func TestParseUserID_AcceptsZitadelSubject(t *testing.T) {
	u, err := id.ParseUserID("345377791925026818")
	require.NoError(t, err)
	assert.Equal(t, "345377791925026818", u.String())
	assert.False(t, u.IsZero())
}

func TestParseUserID_RejectsOtherFormatsWithoutLeakingTheValue(t *testing.T) {
	for _, s := range []string{"", "0193b0c6-7d2e-7c3a-9f10-2b5d8e4a1c00", "12a", strings.Repeat("1", 65)} {
		_, err := id.ParseUserID(s)
		require.ErrorIs(t, err, id.ErrInvalid, s)
		if s != "" {
			assert.NotContains(t, err.Error(), s)
		}
	}
}

func TestUserID_RoundTripsThroughJSON(t *testing.T) {
	in := struct{ User id.UserID }{id.MustParseUserID("2930")}
	b, err := json.Marshal(in)
	require.NoError(t, err)
	assert.JSONEq(t, `{"User":"2930"}`, string(b))

	var out struct{ User id.UserID }
	require.NoError(t, json.Unmarshal(b, &out))
	assert.Equal(t, in, out)
	require.Error(t, json.Unmarshal([]byte(`{"User":"abc"}`), &out))
}
