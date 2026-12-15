package id_test

import (
	"encoding/json"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/id"
)

type (
	campaign struct{}
	donation struct{}
)

type (
	CampaignID = id.ID[campaign]
	DonationID = id.ID[donation]
)

const v7 = "01936b2e-8f5a-7c3d-9e4f-0123456789ab"

func TestNew_GeneratesAVersion7ThatParsesBack(t *testing.T) {
	c := id.New[campaign]()

	parsed, err := id.Parse[campaign](c.String())
	require.NoError(t, err)
	assert.Equal(t, c, parsed)
	assert.False(t, c.IsZero())
}

func TestNew_IsOrderedEvenWithinTheSameMillisecond(t *testing.T) {
	ids := make([]CampaignID, 1000)
	for i := range ids {
		ids[i] = id.New[campaign]()
	}
	for i := 1; i < len(ids); i++ {
		require.Equal(t, -1, ids[i-1].UUID().Compare(ids[i].UUID()))
	}
}

func TestParse_NormalizesUppercase(t *testing.T) {
	c, err := id.Parse[campaign](strings.ToUpper(v7))

	require.NoError(t, err)
	assert.Equal(t, v7, c.String())
}

func TestParse_RejectsWithoutShowingTheValue(t *testing.T) {
	cases := map[string]string{
		"lixo":           "not-a-uuid",
		"versão 4":       "f81d4fae-7dec-41d0-a765-00a0c91e6bf6",
		"sem hífens":     strings.ReplaceAll(v7, "-", ""),
		"com chaves":     "{" + v7 + "}",
		"urn":            "urn:uuid:" + v7,
		"variante":       "01936b2e-8f5a-7c3d-0e4f-0123456789ab",
		"vazio":          "",
		"nil":            "00000000-0000-0000-0000-000000000000",
		"um a mais":      v7 + "0",
		"espaço no fim":  v7[:35] + " ",
		"letra não hexa": "01936b2e-8f5a-7c3d-9e4f-0123456789ag",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := id.Parse[campaign](input)

			require.ErrorIs(t, err, id.ErrInvalid)
			assert.Equal(t, "invalid id: expected a UUIDv7 for campaign", err.Error())
		})
	}
}

func TestFromUUID_ChecksTheVersion(t *testing.T) {
	_, err := id.FromUUID[donation](uuid.NewV4())
	require.ErrorIs(t, err, id.ErrInvalid)

	d, err := id.FromUUID[donation](uuid.MustParse(v7))
	require.NoError(t, err)
	assert.Equal(t, v7, d.String())
}

func TestJSON_RoundTripsAsAString(t *testing.T) {
	type payload struct {
		Campaign CampaignID `json:"campaign_id"`
	}
	in := payload{Campaign: id.MustParse[campaign](v7)}

	b, err := json.Marshal(in)
	require.NoError(t, err)
	assert.JSONEq(t, `{"campaign_id":"`+v7+`"}`, string(b))

	var out payload
	require.NoError(t, json.Unmarshal(b, &out))
	assert.Equal(t, in, out)

	require.ErrorIs(t, json.Unmarshal([]byte(`{"campaign_id":"x"}`), &out), id.ErrInvalid)
}

func TestZeroValue_IsZero(t *testing.T) {
	var d DonationID

	assert.True(t, d.IsZero())
}

// Não compila, e é o objetivo do pacote:
//
//	var c CampaignID = id.New[donation]()
