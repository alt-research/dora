package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/services"
)

func downloadProfile() string {
	if specs := services.GlobalBeaconService.GetChainState().GetSpecs(); specs != nil {
		return specs.ConsensusProfile
	}
	return ""
}

// Private exports bind the actual full header, bid, opaque transaction trie and
// withdrawals. A stock header's unsupported hash is never marked as matching.
func resolvePrivateBlockDownload(ctx context.Context, data *services.CombinedBlockResponse) (*pqc.BlockExport, error) {
	if downloadProfile() == pqc.PublicProfile {
		if err := services.ValidatePublicEnvelope(data); err != nil {
			return nil, err
		}
	}
	payload, err := resolveExecutionPayload(data)
	if err != nil {
		return nil, err
	}
	if data.Block.Message.Body.SignedExecutionPayloadBid == nil || data.Block.Message.Body.SignedExecutionPayloadBid.Message == nil {
		return nil, fmt.Errorf("execution payload bid unavailable")
	}
	wires := make([][]byte, len(payload.Transactions))
	for i, v := range payload.Transactions {
		wires[i] = v
	}
	withdrawals := make([]*types.Withdrawal, len(payload.Withdrawals))
	for i, w := range payload.Withdrawals {
		withdrawals[i] = &types.Withdrawal{Index: uint64(w.Index), Validator: uint64(w.ValidatorIndex), Address: common.Address(w.Address), Amount: uint64(w.Amount)}
	}
	callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for i, client := range services.GlobalBeaconService.GetExecutionClients() {
		if i >= 2 || callCtx.Err() != nil {
			break
		}
		one, cancelOne := context.WithTimeout(callCtx, time.Second)
		raw, e := client.GetRPCClient().GetPQHeaderJSON(one, common.Hash(payload.BlockHash))
		cancelOne()
		if e != nil {
			continue
		}
		return pqc.BuildBlockExport(downloadProfile(), raw, common.Hash(payload.BlockHash), common.Hash(data.Block.Message.Body.SignedExecutionPayloadBid.Message.BlockHash), wires, payload.DependencyProof, withdrawals)
	}
	return nil, fmt.Errorf("complete private execution header unavailable from configured clients")
}
