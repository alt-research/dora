package services

import (
	"context"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/dora/pqc"
)

// ExecutionPayloadStates checks actual EL inclusion independently of beacon
// canonicality and retained index flags. It never mutates indexed history.
func (bs *ChainService) ExecutionPayloadStates(ctx context.Context, blocks []*dbtypes.Slot) map[uint64]string {
	spec := bs.GetChainState().GetSpecs()
	if spec == nil || !pqc.IsSupportedProfile(spec.ConsensusProfile) {
		return nil // retain other networks' existing display rules
	}
	return executionPayloadStates(ctx, blocks, func(ctx context.Context, number uint64) common.Hash {
		for i, client := range bs.GetExecutionClients() {
			if i >= 2 || ctx.Err() != nil {
				break
			}
			call, cancel := context.WithTimeout(ctx, time.Second)
			hash, err := client.GetRPCClient().GetPQCanonicalHash(call, number)
			cancel()
			if err == nil && hash != (common.Hash{}) {
				return hash
			}
		}
		return common.Hash{}
	})
}

func executionPayloadStates(ctx context.Context, blocks []*dbtypes.Slot, lookup func(context.Context, uint64) common.Hash) map[uint64]string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	numbers := make(map[uint64]struct{})
	for _, block := range blocks {
		if block != nil && block.HasRevealedExecutionPayload(true) && len(block.EthBlockHash) == 32 {
			numbers[*block.EthBlockNumber] = struct{}{}
		}
	}
	jobs := make(chan uint64)
	hashes := make(map[uint64]common.Hash)
	var mu sync.Mutex
	var workers sync.WaitGroup
	for range 4 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for number := range jobs {
				var hash common.Hash
				if ctx.Err() == nil {
					hash = lookup(ctx, number)
				}
				mu.Lock()
				hashes[number] = hash
				mu.Unlock()
			}
		}()
	}
	for number := range numbers {
		jobs <- number
	}
	close(jobs)
	workers.Wait()
	result := make(map[uint64]string)
	for _, block := range blocks {
		if block != nil && block.HasRevealedExecutionPayload(true) && len(block.EthBlockHash) == 32 {
			result[block.BlockUid] = canonicalPayloadStatus(hashes[*block.EthBlockNumber], common.BytesToHash(block.EthBlockHash))
		}
	}
	return result
}
