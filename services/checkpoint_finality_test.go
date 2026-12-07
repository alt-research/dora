package services

import (
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"testing"
)

func TestFinalizedCheckpointDoesNotFinalizeItsWholeEpoch(t *testing.T) {
	root := phase0.Root{1}
	wrong := phase0.Root{2}
	for _, tc := range []struct {
		slot uint64
		root []byte
		want bool
	}{
		{79, nil, true}, {80, root[:], true}, {80, wrong[:], false}, {81, root[:], false}, {87, root[:], false},
	} {
		if got := FinalizedByCheckpoint(tc.slot, tc.root, 80, root); got != tc.want {
			t.Fatalf("slot %d: got %v", tc.slot, got)
		}
	}
}
