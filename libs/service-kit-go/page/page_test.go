package page_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/page"
)

func TestSize_UsesTheDefaultAndTheMaximum(t *testing.T) {
	assert.Equal(t, page.DefaultSize, page.Size(0))
	assert.Equal(t, page.DefaultSize, page.Size(-3))
	assert.Equal(t, 7, page.Size(7))
	assert.Equal(t, page.MaxSize, page.Size(500))
}

func TestTrim_TellsIfThereIsANextPage(t *testing.T) {
	items, more := page.Trim([]int{1, 2, 3}, 2)
	assert.Equal(t, []int{1, 2}, items)
	assert.True(t, more)

	items, more = page.Trim([]int{1, 2}, 2)
	assert.Equal(t, []int{1, 2}, items)
	assert.False(t, more)
}

type cursor struct {
	LastID string `json:"last_id"`
}

func TestToken_RoundTrips(t *testing.T) {
	token, err := page.EncodeToken(&cursor{LastID: "0193b0c6"})
	require.NoError(t, err)
	assert.NotContains(t, token, "0193b0c6", "o token é opaco")

	var got cursor
	ok, err := page.DecodeToken(token, &got)

	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "0193b0c6", got.LastID)
}

func TestToken_EmptyMeansFirstOrLastPage(t *testing.T) {
	var none *cursor
	token, err := page.EncodeToken(none)
	require.NoError(t, err)
	assert.Empty(t, token)

	var got cursor
	ok, err := page.DecodeToken("", &got)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestDecodeToken_RejectsGarbage(t *testing.T) {
	var got cursor
	for _, token := range []string{"%%%", "bm90IGpzb24"} { // o segundo é "not json"
		_, err := page.DecodeToken(token, &got)
		require.ErrorIs(t, err, page.ErrTokenInvalid, token)
	}
}
