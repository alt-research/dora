package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

// GetPQHeaderJSON retains private header fields that go-ethereum does not know.
// Only configured endpoints and an already indexed block hash are used.
func (ec *ExecutionClient) GetPQHeaderJSON(ctx context.Context, hash common.Hash) (json.RawMessage, error) {
	if ec.rpcClient == nil {
		return nil, fmt.Errorf("execution RPC is not initialized")
	}
	var raw json.RawMessage
	if err := ec.rpcClient.CallContext(ctx, &raw, "eth_getBlockByHash", hash, false); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("execution header unavailable")
	}
	return raw, nil
}

// GetPQCanonicalHash checks the canonical EL number mapping independently of
// retained beacon payload history, which can contain revealed losing payloads.
func (ec *ExecutionClient) GetPQCanonicalHash(ctx context.Context, number uint64) (common.Hash, error) {
	if ec.rpcClient == nil {
		return common.Hash{}, fmt.Errorf("execution RPC is not initialized")
	}
	var result *struct {
		Hash   common.Hash    `json:"hash"`
		Number hexutil.Uint64 `json:"number"`
	}
	if err := ec.rpcClient.CallContext(ctx, &result, "eth_getBlockByNumber", hexutil.EncodeUint64(number), false); err != nil {
		return common.Hash{}, err
	}
	if result == nil || uint64(result.Number) != number || result.Hash == (common.Hash{}) {
		return common.Hash{}, fmt.Errorf("canonical execution mapping unavailable")
	}
	return result.Hash, nil
}

// GetPQTransactionInclusion resolves the node's receipt without reinterpreting
// private Frame receipt fields, then confirms its canonical number/hash mapping.
func (ec *ExecutionClient) GetPQTransactionInclusion(ctx context.Context, hash common.Hash) (common.Hash, error) {
	if ec.rpcClient == nil {
		return common.Hash{}, fmt.Errorf("execution RPC is not initialized")
	}
	var result *struct {
		Hash      common.Hash    `json:"transactionHash"`
		BlockHash common.Hash    `json:"blockHash"`
		Number    hexutil.Uint64 `json:"blockNumber"`
	}
	if err := ec.rpcClient.CallContext(ctx, &result, "eth_getTransactionReceipt", hash); err != nil {
		return common.Hash{}, err
	}
	if result == nil || result.Hash != hash || result.BlockHash == (common.Hash{}) {
		return common.Hash{}, fmt.Errorf("transaction inclusion unavailable")
	}
	canonical, err := ec.GetPQCanonicalHash(ctx, uint64(result.Number))
	if err != nil || canonical != result.BlockHash {
		return common.Hash{}, fmt.Errorf("receipt does not resolve to a canonical execution block")
	}
	return canonical, nil
}

// GetPublicAggregation reads only the summary. Proof bytes already come
// from the beacon envelope. Pre-upgrade nodes may lack the method.
func (ec *ExecutionClient) GetPublicAggregation(ctx context.Context, hash common.Hash) (json.RawMessage, error) {
	if ec.rpcClient == nil {
		return nil, fmt.Errorf("execution RPC is not initialized")
	}
	var raw json.RawMessage
	if err := ec.rpcClient.CallContext(ctx, &raw, "eth_getBlockAggregation8288", hash, false); err != nil {
		return nil, err
	}
	return raw, nil
}
