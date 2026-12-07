package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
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
