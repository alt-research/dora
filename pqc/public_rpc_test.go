package pqc

import (
	"encoding/json"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethpandaops/spamoor/txtypes"
	"github.com/stretchr/testify/require"
)

// Exercise nested EL RPC fields for the whole P0 corpus, including inline
// proof bytes and mixed Mode 3/5 prefixes absent from the live sender.
func TestPublicFrameRPCPinnedIDs(t *testing.T) {
	var vectors struct {
		Cases []struct {
			Name, Wire string
			ID         string `json:"tx_hash"`
		}
	}
	require.NoError(t, json.Unmarshal(fixtureRC3(t, "vectors.json"), &vectors))
	require.Len(t, vectors.Cases, 7)
	for _, v := range vectors.Cases {
		t.Run(v.Name, func(t *testing.T) {
			tx, err := DecodeDisplayTransaction(PublicProfile, common.FromHex(v.Wire))
			require.NoError(t, err)
			f := tx.Inner().(*txtypes.FrameTx)
			frames := make([]map[string]any, len(f.Frames))
			for i, frame := range f.Frames {
				frames[i] = map[string]any{
					"mode": hexutil.Uint64(frame.Mode), "flags": hexutil.Uint64(frame.Flags), "target": frame.Target,
					"limits": map[string]hexutil.Uint64{"execution": hexutil.Uint64(frame.Limits.Execution), "state": hexutil.Uint64(frame.Limits.State)},
					"value":  frame.Value.Hex(), "data": hexutil.Bytes(frame.Data),
				}
			}
			raw, err := json.Marshal(map[string]any{
				"type": "0x6", "chainId": f.ChainID.Hex(), "nonceKeys": []string{}, "nonceSeq": hexutil.Uint64(f.NonceSeq),
				"sender": f.Sender, "frames": frames, "blobVersionedHashes": f.BlobHashes,
				"fees": map[string]string{"maxFee": f.Fees.MaxFee.Hex(), "maxPriorityFeePerGas": f.Fees.GasTipCap.Hex()},
			})
			require.NoError(t, err)
			id, err := PublicFrameRPCID(raw)
			require.NoError(t, err)
			require.Equal(t, common.HexToHash(v.ID), id)
		})
	}
}
