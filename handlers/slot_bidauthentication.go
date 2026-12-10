package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ethpandaops/dora/db"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/types/models"
)

func getBidAuthenticationFacts(ctx context.Context, slot, offset uint64, includeJSON bool) ([]*models.BidAuthentication, bool, error) {
	entries, more, err := db.GetBidAuthentications(ctx, slot, offset, includeJSON)
	if err != nil {
		return nil, false, err
	}
	facts := make([]*models.BidAuthentication, 0, len(entries))
	for _, entry := range entries {
		fact := &models.BidAuthentication{WireID: fmt.Sprintf("0x%x", entry.WireID), Observer: entry.Observer, SeenOffset: entry.SeenOffset, Authentication: pqc.SummarizeSignature(entry.Signature)}
		if includeJSON {
			fact.Signature = fmt.Sprintf("0x%x", entry.Signature)
			fact.SignedJSON = string(entry.SignedJSON)
		}
		facts = append(facts, fact)
	}
	return facts, more, nil
}

// serveBidAuthentication uses the existing bidseen route with explicit bounded
// pagination. It bypasses legacy observations/cache and preserves query errors.
func serveBidAuthentication(w http.ResponseWriter, r *http.Request, slot uint64) {
	offset := uint64(0)
	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
		offset = parsed
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	facts, more, err := getBidAuthenticationFacts(ctx, slot, offset, true)
	if err != nil {
		http.Error(w, "Signed bid observations unavailable", http.StatusServiceUnavailable)
		return
	}
	response := struct {
		Slot         uint64                      `json:"slot"`
		Offset       uint64                      `json:"offset"`
		NextOffset   uint64                      `json:"next_offset"`
		HasMore      bool                        `json:"has_more"`
		Verification string                      `json:"verification"`
		Observations []*models.BidAuthentication `json:"observations"`
	}{slot, offset, offset + uint64(len(facts)), more, "Observed public wire evidence; no independent signature verification", facts}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
