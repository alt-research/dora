package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/utils"
)

func TestDisabledActionsAreUnavailableRatherThanServerFailures(t *testing.T) {
	old := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = old }()
	for name, action := range map[string]http.HandlerFunc{
		"validator deposit":       SubmitDeposit,
		"validator withdrawal":    SubmitWithdrawal,
		"validator consolidation": SubmitConsolidation,
		"builder deposit":         SubmitBuilderDeposit,
		"builder exit":            SubmitBuilderExit,
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			action(w, httptest.NewRequest(http.MethodGet, "/disabled", nil))
			if w.Code != http.StatusNotFound {
				t.Fatalf("disabled action status %d: %s", w.Code, w.Body.String())
			}
		})
	}
}
