package pqc

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

type NativePTCObservation struct {
	WireID            string            `json:"wire_id"`
	ValidatorIndex    uint64            `json:"validator_index"`
	Observer          string            `json:"observer"`
	SeenOffset        int32             `json:"seen_offset_ms"`
	PayloadPresent    bool              `json:"payload_present"`
	BlobDataAvailable bool              `json:"blob_data_available"`
	Authentication    *SignatureSummary `json:"authentication" ssz-type:"optional"`
	Membership        string            `json:"membership"`
	Positions         []uint64          `json:"positions"`
	SignedJSON        json.RawMessage   `json:"signed_message,omitempty"`
}

// NativePTCView reports observed public messages, never inferred non-voters.
// Counts are lower bounds for this bounded page, not consensus/quorum verdicts.
type NativePTCView struct {
	Native                bool                    `json:"native"`
	Slot                  uint64                  `json:"slot"`
	BlockRoot             string                  `json:"block_root"`
	Status                string                  `json:"observation_status"`
	Note                  string                  `json:"note"`
	CommitteeSize         uint64                  `json:"committee_size"`
	CommitteeAvailable    bool                    `json:"committee_available"`
	Offset                uint64                  `json:"offset"`
	NextOffset            uint64                  `json:"next_offset"`
	HasMore               bool                    `json:"has_more"`
	ObservedPositions     *uint64                 `json:"observed_positions,omitempty" ssz-type:"optional"`
	ObservedValidators    uint64                  `json:"observed_validators"`
	ConflictingValidators []uint64                `json:"conflicting_observed_validators"`
	Observations          []*NativePTCObservation `json:"observations"`
}

func BuildNativePTCView(slot uint64, root phase0.Root, size uint64, committee []phase0.ValidatorIndex, rows []*dbtypes.NativePTCObservation, more bool, offset uint64, includeJSON bool) (*NativePTCView, error) {
	view := &NativePTCView{Native: true, Slot: slot, BlockRoot: fmt.Sprintf("0x%x", root[:]), Status: "unavailable",
		Note:          "Native PQ PTC messages vote for this slot and are not embedded in blocks. Retained node observations are not independent cryptographic verification. Missing observations do not establish non-voters. Counts cover this page only.",
		CommitteeSize: size, CommitteeAvailable: size > 0 && uint64(len(committee)) == size, Offset: offset, NextOffset: offset + uint64(len(rows)), HasMore: more, ConflictingValidators: []uint64{}, Observations: []*NativePTCObservation{}}
	if len(rows) > 0 {
		view.Status = "observed"
	}
	if more {
		view.Status = "partial"
	}
	seen := map[uint64]bool{}
	positions := map[uint64]bool{}
	flags := map[uint64][2]bool{}
	conflicts := map[uint64]bool{}
	for _, row := range rows {
		if row == nil || len(row.SignedJSON) == 0 || len(row.SignedJSON) > 8192 || row.Slot != slot || !bytes.Equal(row.BlockRoot, root[:]) {
			return nil, fmt.Errorf("PTC observation scope differs")
		}
		var message pq.PayloadAttestationMessageV022
		if err := json.Unmarshal(row.SignedJSON, &message); err != nil || message.Data == nil {
			return nil, fmt.Errorf("PTC signed evidence malformed")
		}
		digest := sha256.Sum256(row.SignedJSON)
		if !bytes.Equal(row.WireID, digest[:]) || uint64(message.ValidatorIndex) != row.ValidatorIndex || uint64(message.Data.Slot) != slot || message.Data.BeaconBlockRoot != root {
			return nil, fmt.Errorf("PTC signed evidence identity differs")
		}
		fact := &NativePTCObservation{WireID: fmt.Sprintf("0x%x", row.WireID), ValidatorIndex: row.ValidatorIndex, Observer: row.Observer, SeenOffset: row.SeenOffset, PayloadPresent: message.Data.PayloadPresent, BlobDataAvailable: message.Data.BlobDataAvailable, Authentication: SummarizeSignature(message.NativeXMSSSignature[:]), Membership: "unavailable", Positions: []uint64{}}
		if includeJSON {
			fact.SignedJSON = append(json.RawMessage(nil), row.SignedJSON...)
		}
		if view.CommitteeAvailable {
			fact.Membership = "not_in_committee"
			for i, member := range committee {
				if member == message.ValidatorIndex {
					fact.Positions = append(fact.Positions, uint64(i))
					positions[uint64(i)] = true
					fact.Membership = "member"
				}
			}
		}
		seen[row.ValidatorIndex] = true
		value := [2]bool{message.Data.PayloadPresent, message.Data.BlobDataAvailable}
		if before, ok := flags[row.ValidatorIndex]; ok && before != value {
			conflicts[row.ValidatorIndex] = true
		}
		flags[row.ValidatorIndex] = value
		view.Observations = append(view.Observations, fact)
	}
	view.ObservedValidators = uint64(len(seen))
	if view.CommitteeAvailable {
		count := uint64(len(positions))
		view.ObservedPositions = &count
	}
	for validator := range conflicts {
		view.ConflictingValidators = append(view.ConflictingValidators, validator)
	}
	sort.Slice(view.ConflictingValidators, func(i, j int) bool { return view.ConflictingValidators[i] < view.ConflictingValidators[j] })
	return view, nil
}
