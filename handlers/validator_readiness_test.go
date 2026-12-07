package handlers

import (
	"github.com/ethpandaops/dora/types/models"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestValidatorPageRetriesIncompleteStartupData(t *testing.T) {
	complete := &models.ValidatorPageData{BalanceResolved: true, XMSSPublicKey: make([]byte, 32), VRFRoot: make([]byte, 32)}
	require.Equal(t, 10*time.Minute, validatorPageCacheTimeout(complete))
	missingVRF := *complete
	missingVRF.VRFRoot = nil
	require.Equal(t, 5*time.Second, validatorPageCacheTimeout(&missingVRF), "a missing startup VRF root must not disappear for ten minutes")
	missingBalance := *complete
	missingBalance.BalanceResolved = false
	require.Equal(t, 5*time.Second, validatorPageCacheTimeout(&missingBalance))
	legacy := &models.ValidatorPageData{BalanceResolved: true}
	require.Equal(t, 10*time.Minute, validatorPageCacheTimeout(legacy))
}
