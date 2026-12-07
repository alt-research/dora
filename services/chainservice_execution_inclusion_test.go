package services

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethpandaops/dora/dbtypes"
)

func TestExecutionInclusionUsesELMappingAndPreservesRetainedMetadata(t *testing.T) {
	number := uint64(314)
	canonical, losing := common.HexToHash("0x1"), common.HexToHash("0x2")
	rows := []*dbtypes.Slot{
		{BlockUid: 123, Status: dbtypes.Canonical, PayloadStatus: dbtypes.PayloadStatusCanonical, EthBlockNumber: &number, EthBlockHash: losing[:]},
		{BlockUid: 987, Status: dbtypes.Canonical, PayloadStatus: dbtypes.PayloadStatusOrphaned, EthBlockNumber: &number, EthBlockHash: canonical[:]},
	}
	var calls atomic.Int32
	states := executionPayloadStates(context.Background(), rows, func(context.Context, uint64) common.Hash { calls.Add(1); return canonical })
	if calls.Load() != 1 || states[123] != "orphaned" || states[987] != "canonical" {
		t.Fatalf("sparse UID / shared height inclusion mismatch: %+v", states)
	}
	if rows[0].Status != dbtypes.Canonical || rows[0].PayloadStatus != dbtypes.PayloadStatusCanonical || rows[1].PayloadStatus != dbtypes.PayloadStatusOrphaned {
		t.Fatal("historical beacon/index metadata was rewritten")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	states = executionPayloadStates(ctx, rows, func(context.Context, uint64) common.Hash { t.Error("cancelled lookup ran"); return canonical })
	if states[123] != "unavailable" || states[987] != "unavailable" {
		t.Fatal("unavailable EL became a canonicality verdict")
	}
}
