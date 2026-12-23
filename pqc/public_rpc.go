package pqc

import (
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethpandaops/spamoor/txtypes"
)

// PublicFrameRPCID reconstructs the seven-field P0 envelope from eth_getBlockByHash.
// The display model adds a signature list and accepts missing fields as zeroes.
// Neither is suitable for checking the reported transaction ID.
func PublicFrameRPCID(raw json.RawMessage) (common.Hash, error) {
	var tx struct {
		Type      hexutil.Uint64
		ChainID   *hexutil.Big
		NonceKeys *[]hexutil.Big
		NonceSeq  *hexutil.Uint64
		Sender    *common.Address
		Frames    []struct {
			Mode, Flags *hexutil.Uint64
			Target      json.RawMessage
			Limits      struct{ Execution, State *hexutil.Uint64 }
			Value       *hexutil.Big
			Data        *hexutil.Bytes
		}
		Signatures          []json.RawMessage
		Fees                struct{ MaxFee, MaxPriorityFeePerGas *hexutil.Big }
		BlobVersionedHashes []common.Hash
	}
	if err := json.Unmarshal(raw, &tx); err != nil {
		return common.Hash{}, err
	}
	if tx.Type != txtypes.FrameTxType || tx.ChainID == nil || tx.NonceKeys == nil || len(*tx.NonceKeys) != 0 || tx.NonceSeq == nil || tx.Sender == nil ||
		len(tx.Signatures) != 0 || len(tx.Frames) == 0 || len(tx.Frames) > txtypes.MaxFrames ||
		tx.Fees.MaxFee == nil || tx.Fees.MaxPriorityFeePerGas == nil {
		return common.Hash{}, fmt.Errorf("invalid or incomplete P0 Frame envelope")
	}
	frames := make([]NativeFrame, len(tx.Frames))
	for i, f := range tx.Frames {
		if f.Mode == nil || *f.Mode > 5 || f.Flags == nil || *f.Flags > 255 ||
			f.Limits.Execution == nil || f.Limits.State == nil || f.Value == nil || f.Data == nil {
			return common.Hash{}, fmt.Errorf("invalid or incomplete P0 frame %d", i)
		}
		// A null target resolves to the sender. A zero address has distinct wire bytes.
		var target *common.Address
		if err := json.Unmarshal(f.Target, &target); err != nil {
			return common.Hash{}, fmt.Errorf("P0 frame %d target: %w", i, err)
		}
		frame := &frames[i]
		frame.Mode, frame.Flags = uint8(*f.Mode), uint8(*f.Flags)
		if target != nil {
			frame.Target = target.Bytes()
		}
		frame.Limits.Execution, frame.Limits.State = uint64(*f.Limits.Execution), uint64(*f.Limits.State)
		frame.Value, frame.Data = f.Value.ToInt(), *f.Data
	}
	fees := []any{tx.Fees.MaxFee.ToInt(), tx.Fees.MaxPriorityFeePerGas.ToInt()}
	payload, err := rlp.EncodeToBytes([]any{tx.ChainID.ToInt(), []any{}, uint64(*tx.NonceSeq), *tx.Sender, frames, fees, tx.BlobVersionedHashes})
	if err != nil {
		return common.Hash{}, err
	}
	return TransactionID(PublicProfile, append([]byte{txtypes.FrameTxType}, payload...))
}
