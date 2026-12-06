package beacon

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGenesisBackfillDoesNotRequestTheZeroParentRoot(t *testing.T) {
	// No client, pool or RPC exists: reaching any dependency would panic. The
	// real pre-genesis network exposed the former erroneous zero-root request.
	client := &Client{}
	require.NoError(t, client.backfillParentBlocks(&Block{Slot: 0}))
	require.Error(t, client.backfillParentBlocks(nil))
}
