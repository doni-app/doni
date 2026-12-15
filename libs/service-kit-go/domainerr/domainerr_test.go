package domainerr_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/doni-app/doni/libs/service-kit-go/domainerr"
)

var (
	errCampaignNotFound = domainerr.NotFound("CAMPAIGN_NOT_FOUND")
	errCampaignNotDraft = domainerr.Rule("CAMPAIGN_NOT_DRAFT")
	errNotOrganizer     = domainerr.PermissionDenied("NOT_ORGANIZER")
)

func TestConstructors_SetKindAndCode(t *testing.T) {
	assert.Equal(t, domainerr.KindNotFound, errCampaignNotFound.Kind)
	assert.Equal(t, domainerr.KindRule, errCampaignNotDraft.Kind)
	assert.Equal(t, domainerr.KindPermissionDenied, errNotOrganizer.Kind)
	assert.Equal(t, "CAMPAIGN_NOT_DRAFT", errCampaignNotDraft.Error())
}

func TestIs_FindsTheVariableEvenWhenWrapped(t *testing.T) {
	err := fmt.Errorf("publish campaign: %w", errCampaignNotDraft)

	require.ErrorIs(t, err, errCampaignNotDraft)
	require.NotErrorIs(t, err, errCampaignNotFound)
}

func TestIs_TwoVariablesWithTheSameCodeAreDifferentErrors(t *testing.T) {
	other := domainerr.Rule("CAMPAIGN_NOT_DRAFT")

	require.NotErrorIs(t, errCampaignNotDraft, other)
}

func TestAs_ReturnsTheDomainErrorInsideAWrap(t *testing.T) {
	de, ok := domainerr.As(fmt.Errorf("context: %w", errNotOrganizer))

	require.True(t, ok)
	assert.Equal(t, domainerr.KindPermissionDenied, de.Kind)
}

func TestAs_ReturnsFalseForOtherErrors(t *testing.T) {
	_, ok := domainerr.As(errors.New("database is down"))

	require.False(t, ok)
}
