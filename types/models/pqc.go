package models

import "github.com/ethpandaops/dora/pqc"

// PQBlockResponse is cached briefly, including unavailable and orphaned data,
// so late envelopes and chain status are re-evaluated on subsequent visits.
type PQBlockResponse struct {
	Block *pqc.Block `json:"block" ssz-type:"optional"`
}
type PQCPageData struct {
	OrphanedPayloads  uint64             `json:"orphaned_payloads"`
	RepeatedPayloads  uint64             `json:"repeated_payloads"`
	Service           *pqc.ServiceStatus `json:"service,omitempty" ssz-type:"optional"`
	Profile           string             `json:"profile"`
	SDKRevision       string             `json:"sdk_revision"`
	Native            bool               `json:"native"`
	Supported         bool               `json:"supported"`
	Blocks            []*pqc.Block       `json:"blocks"`
	AggregateBlocks   uint64             `json:"aggregate_blocks"`
	InlineBlocks      uint64             `json:"inline_blocks"`
	UnavailableBlocks uint64             `json:"unavailable_blocks"`
	Claims            uint64             `json:"claims"`
	PQTransactions    uint64             `json:"pq_transactions"`
	ProofBytes        uint64             `json:"proof_bytes"`
	Before            uint64             `json:"before"`
	NextBefore        uint64             `json:"next_before"`
	HasMore           bool               `json:"has_more"`
	Incomplete        bool               `json:"incomplete"`
}
