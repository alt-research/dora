package models

import "github.com/ethpandaops/dora/pqc"

// BidAuthentication exposes observed public bytes, not an SDK verification claim.
type BidAuthentication struct {
	WireID         string                `json:"wire_id"`
	Observer       string                `json:"observer"`
	SeenOffset     int32                 `json:"seen_offset_ms"`
	Authentication *pqc.SignatureSummary `json:"authentication" ssz-type:"optional"`
	Signature      string                `json:"signature,omitempty"`
	SignedJSON     string                `json:"signed_json,omitempty"`
}
