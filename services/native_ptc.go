package services

import (
	"context"
	"time"

	"github.com/ethpandaops/dora/blockdb"
	"github.com/ethpandaops/dora/db"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

func (bs *ChainService) GetNativePTCView(ctx context.Context, root phase0.Root, slot phase0.Slot, offset uint64, includeJSON bool) (*pqc.NativePTCView, error) {
	state := bs.consensusPool.GetChainState()
	epoch := state.EpochOfSlot(slot)
	size := state.GetSpecs().PtcSizeAtEpoch(epoch)
	var committee []phase0.ValidatorIndex
	// Native committees are available from an exact state/slot RPC even when
	// historical local epoch-duty metadata was never indexed or was pruned.
	client := bs.beaconIndexer.GetReadyClientByBlockRoot(root, true)
	if client == nil {
		client = bs.beaconIndexer.GetReadyClient(true)
	}
	if client != nil {
		call, cancel := context.WithTimeout(ctx, 3*time.Second)
		members, err := client.GetClient().GetRPCClient().GetNativePTCCommittee(call, root, slot, size)
		cancel()
		if err == nil {
			committee = members
		}
	}
	// Require the requested block's actual shuffling identity. Do not substitute
	// canonical duties when an orphan's exact committee cannot be recovered.
	if depRoot, ok := bs.ResolveDependentRoot(ctx, epoch, root); committee == nil && ok {
		if handle := bs.findEpochStatsByDependentRoot(epoch, depRoot); handle != nil {
			if values := handle.GetOrLoadValues(ctx, bs.beaconIndexer, true, false); values != nil {
				index := int(state.SlotToSlotIndex(slot))
				if index < len(values.PtcDuties) && uint64(len(values.PtcDuties[index])) == size {
					members := make([]phase0.ValidatorIndex, 0, size)
					for _, active := range values.PtcDuties[index] {
						if int(active) >= len(values.ActiveIndices) {
							members = nil
							break
						}
						members = append(members, values.ActiveIndices[active])
					}
					committee = members
				}
			}
		}
		if committee == nil && blockdb.GlobalBlockDb != nil && blockdb.GlobalBlockDb.SupportsDuties() {
			first := uint64(state.EpochStartSlot(epoch))
			if members, err := blockdb.GlobalBlockDb.GetSlotPtcForRoot(ctx, first, uint64(slot), depRoot); err == nil && uint64(len(members)) == size {
				committee = toValidatorIndices(members)
			}
		}
	}
	rows, more, err := db.GetNativePTCObservations(ctx, root[:], uint64(slot), offset)
	if err != nil {
		return nil, err
	}
	return pqc.BuildNativePTCView(uint64(slot), root, size, committee, rows, more, offset, includeJSON)
}
