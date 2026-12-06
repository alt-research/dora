package dbtypes

import "testing"

func TestBidDoesNotImplyTransactionInclusion(t *testing.T) {
	number := uint64(0)
	for _, test := range []struct {
		name string
		epbs bool
		slot Slot
		want bool
	}{
		{"historical-column-unused", false, Slot{}, true},
		{"bid-only", true, Slot{EthBlockHash: []byte{1}}, false},
		{"status-without-payload-fields", true, Slot{PayloadStatus: PayloadStatusCanonical}, false},
		{"canonical-envelope", true, Slot{PayloadStatus: PayloadStatusCanonical, EthBlockNumber: &number}, true},
		{"orphaned-envelope-retained", true, Slot{PayloadStatus: PayloadStatusOrphaned, EthBlockNumber: &number}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.slot.HasRevealedExecutionPayload(test.epbs); got != test.want {
				t.Fatalf("payload present = %v, want %v", got, test.want)
			}
		})
	}
}
