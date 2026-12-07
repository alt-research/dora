package txindexer

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

// The live PQ devnet reached the deferred-payload return with non-nil stats and
// no timing samples. Result logging previously panicked before completion.
func TestDeferredPayloadResultCompletesWithoutTimingSamples(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stats *blockStats
		err   error
	}{
		{"deferred-payload", &blockStats{}, nil},
		{"failed-block", nil, errors.New("unavailable payload")},
		{"partial-block", &blockStats{processing: []time.Duration{time.Millisecond}}, nil},
		{"complete-block", &blockStats{processing: []time.Duration{time.Millisecond, time.Millisecond}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			logger := logrus.New()
			logger.SetOutput(&output)
			indexer := &TxIndexer{logger: logrus.NewEntry(logger)}
			completed := 0
			ref := &BlockRef{Slot: 5302, BlockUID: 347471872, IsRecent: true, onCompletion: func() { completed++ }}
			indexer.finalizeBlockResult(ref, tc.stats, tc.err)
			if completed != 1 {
				t.Fatalf("completion calls = %d, want 1", completed)
			}
			if !strings.Contains(output.String(), "slot=5302") {
				t.Fatal("block result was not logged", output.String())
			}
			if tc.err != nil && !strings.Contains(output.String(), "unavailable payload") {
				t.Fatal("block error was lost", output.String())
			}
		})
	}
}
