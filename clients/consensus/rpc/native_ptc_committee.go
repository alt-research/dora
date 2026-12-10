package rpc

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// GetNativePTCCommittee resolves the requested block's exact post-state, including
// orphan roots. Head/canonical duties are never a replacement for missing data.
func (bc *BeaconClient) GetNativePTCCommittee(ctx context.Context, root phase0.Root, slot phase0.Slot, size uint64) ([]phase0.ValidatorIndex, error) {
	if size == 0 || size > 32 {
		return nil, fmt.Errorf("invalid native PTC committee size")
	}
	// The legacy signed-header decoder only accepts 96-byte BLS signatures.
	// Decode the unsigned header independently and retain native wire selection.
	var header struct {
		Optimistic *bool `json:"execution_optimistic"`
		Data       *struct {
			Root   phase0.Root `json:"root"`
			Header *struct {
				Message   *phase0.BeaconBlockHeader `json:"message"`
				Signature string                    `json:"signature"`
			} `json:"header"`
		} `json:"data"`
	}
	if err := bc.getJSON(ctx, fmt.Sprintf("%s/eth/v1/beacon/headers/0x%x", bc.endpoint, root[:]), &header); err != nil {
		return nil, err
	}
	if header.Optimistic == nil || *header.Optimistic || header.Data == nil || header.Data.Header == nil || header.Data.Header.Message == nil {
		return nil, fmt.Errorf("native PTC header unavailable or optimistic")
	}
	message := header.Data.Header.Message
	signature := header.Data.Header.Signature
	if len(signature) != 2+2*1556 || signature[:2] != "0x" {
		return nil, fmt.Errorf("native PTC header signature family differs")
	}
	if _, err := hex.DecodeString(signature[2:]); err != nil {
		return nil, fmt.Errorf("invalid native header signature DATA")
	}
	calculated, err := message.HashTreeRoot()
	if err != nil || phase0.Root(calculated) != root || header.Data.Root != root || message.Slot != slot {
		return nil, fmt.Errorf("native PTC header identity differs")
	}
	var committee struct {
		Optimistic *bool `json:"execution_optimistic"`
		Data       *struct {
			Slot       uint64   `json:"slot,string"`
			Validators []string `json:"validators"`
		} `json:"data"`
	}
	path := fmt.Sprintf("%s/eth/v1/beacon/states/0x%x/ptc?slot=%d", bc.endpoint, message.StateRoot[:], slot)
	if err = bc.getJSON(ctx, path, &committee); err != nil {
		return nil, err
	}
	if committee.Optimistic == nil || *committee.Optimistic || committee.Data == nil || committee.Data.Slot != uint64(slot) || uint64(len(committee.Data.Validators)) != size {
		return nil, fmt.Errorf("native PTC committee scope differs")
	}
	members := make([]phase0.ValidatorIndex, len(committee.Data.Validators))
	for i, text := range committee.Data.Validators {
		index, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid native PTC member: %w", err)
		}
		members[i] = phase0.ValidatorIndex(index)
	}
	return members, nil
}
