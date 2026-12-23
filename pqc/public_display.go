package pqc

import (
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethpandaops/spamoor/txtypes"
	"github.com/holiman/uint256"
)

// DecodeDisplayTransaction projects the seven-field RC3 wire into Dora's
// presentation model. Keep the original wire for downloads and trie checks.
// The upstream Frame encoder has a different signature list and transaction ID.
func DecodeDisplayTransaction(profile string, wire []byte) (*txtypes.Transaction, error) {
	if profile != PublicProfile || len(wire) == 0 || wire[0] != txtypes.FrameTxType {
		return txtypes.DecodeTx(wire)
	}
	identity, err := TransactionID(profile, wire)
	if err != nil {
		return nil, err
	}
	var observed struct {
		ChainID   *uint256.Int
		NonceKeys []*uint256.Int
		NonceSeq  uint64
		Sender    common.Address
		Frames    []*txtypes.Frame
		Fees      struct{ MaxFee, Priority *uint256.Int }
		Blobs     []common.Hash
	}
	if err := rlp.DecodeBytes(wire[1:], &observed); err != nil {
		return nil, err
	}
	frame := &txtypes.FrameTx{
		ChainID: observed.ChainID, NonceSeq: observed.NonceSeq, Sender: observed.Sender, Frames: observed.Frames,
		Fees:       txtypes.FrameFees{MaxFee: observed.Fees.MaxFee, GasTipCap: observed.Fees.Priority},
		BlobHashes: observed.Blobs, Extensions: txtypes.FrameExtKeyedNonces,
	}
	// The RPC adapter preserves the supplied hash and sender. NewTx would
	// recompute the ID using the upstream wire when rendering a link.
	fields := map[string]any{"type": "0x6", "hash": identity, "from": observed.Sender}
	frame.EncodeJSONTx(fields)
	raw, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	tx, err := txtypes.UnmarshalJSONTx(raw)
	if err != nil {
		return nil, err
	}
	if _, ok := tx.Inner().(*txtypes.FrameTx); !ok {
		return nil, fmt.Errorf("RC3 Frame presentation unavailable")
	}
	return tx, nil
}
