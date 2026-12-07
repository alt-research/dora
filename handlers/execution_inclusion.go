package handlers

import (
	"context"
	"sync"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/dora/services"
)

// The map is populated before the first row is rendered. Resolve its unique
// execution heights once, rather than making an RPC call for every table cell.
func executionInclusionLookup(ctx context.Context, blocks map[uint64]*dbtypes.AssignedSlot) func(uint64) string {
	var once sync.Once
	var states map[uint64]string
	return func(uid uint64) string {
		once.Do(func() {
			rows := make([]*dbtypes.Slot, 0, len(blocks))
			for _, block := range blocks {
				if block != nil {
					rows = append(rows, block.Block)
				}
			}
			states = services.GlobalBeaconService.ExecutionPayloadStates(ctx, rows)
		})
		return states[uid]
	}
}
