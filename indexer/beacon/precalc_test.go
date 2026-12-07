package beacon

import (
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGenesisPrecalculationPreservesStatisticsWithoutParentLookup(t *testing.T) {
	indexer := newTestMetadataIndexer(t, false)
	root := phase0.Root{0x70}
	zero := phase0.Root{}
	indexer.canonicalHead = &Block{Root: root, Slot: 0, parentRoot: &zero, blockIndex: &BlockBodyIndex{}}
	indexer.epochCache = &epochCache{indexer: indexer, statsMap: map[epochStatsKey]*EpochStats{}}
	genesis := indexer.epochCache.createOrGetEpochStats(0, root)
	genesis.ready = true
	genesis.values = &EpochStatsValues{ActiveValidators: 128}
	require.NoError(t, indexer.precalcNextEpochStats(0), "genesis has no parent epoch/block")
	require.Len(t, indexer.epochCache.statsMap, 1, "epoch zero must not create epoch-1 statistics")
	require.Same(t, genesis, indexer.epochCache.getEpochStats(0, root))
	require.Equal(t, uint64(128), genesis.values.ActiveValidators)
	next := indexer.epochCache.createOrGetEpochStats(1, root)
	next.ready = true
	next.values = &EpochStatsValues{ActiveValidators: 128}
	require.NoError(t, indexer.precalcNextEpochStats(1), "positive epochs must keep cached parent-derived statistics")
	require.Len(t, indexer.epochCache.statsMap, 2)
	require.Same(t, next, indexer.epochCache.getEpochStats(1, root))
}
