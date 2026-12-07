package services

import (
	"bytes"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// A finalized checkpoint fixes its root and ancestors, not every later block
// in the checkpoint's epoch. Callers also retain beacon orphan classification.
func FinalizedByCheckpoint(slot uint64, root []byte, checkpointSlot uint64, checkpointRoot phase0.Root) bool {
	return slot < checkpointSlot || (slot == checkpointSlot && len(root) == 32 && bytes.Equal(root, checkpointRoot[:]))
}
