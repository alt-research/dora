package pqc

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSignatureSummaryUsesRetainedFamilyAndCarriedLeaf(t *testing.T) {
	for _, c := range []struct {
		size   int
		family string
	}{{96, "BLS"}, {2404, "leanXMSS SDK0.19"}, {1556, "leanXMSS SDK0.22"}, {97, "Unknown"}} {
		wire := make([]byte, c.size)
		summary := SummarizeSignature(wire)
		require.Equal(t, c.family, summary.Family)
		require.True(t, summary.Empty)
		require.Nil(t, summary.Leaf)
		wire[len(wire)-1] = 1
		summary = SummarizeSignature(wire)
		require.False(t, summary.Empty)
		if c.size == 1556 || c.size == 2404 {
			require.NotNil(t, summary.Leaf)
			require.Zero(t, *summary.Leaf) // leaf zero is valid when the signature is nonempty.
			wire[0], wire[1] = 0x43, 0x01
			summary = SummarizeSignature(wire)
			require.Equal(t, uint64(323), *summary.Leaf)
		} else {
			require.Nil(t, summary.Leaf)
		}
	}
}
