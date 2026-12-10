package pqc

import (
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
)

// BlockExport preserves the private header and opaque transaction wire. The
// dependency proof is separate from block RLP, as in the selected EL profile.
type BlockExport struct {
	RLP  []byte
	JSON map[string]json.RawMessage
}

func BuildBlockExport(profile string, raw json.RawMessage, expected, bid common.Hash, wires [][]byte, proof []byte, withdrawals []*types.Withdrawal) (*BlockExport, error) {
	if !IsSupportedProfile(profile) {
		return nil, fmt.Errorf("unsupported private profile")
	}
	a := Analyze(profile, wires, proof)
	binding := BindHeader(raw, expected, bid, wires, a)
	if binding.Status != "match" {
		return nil, fmt.Errorf("private block header: %s", binding.Error)
	}
	var h types.Header
	if err := json.Unmarshal(raw, &h); err != nil {
		return nil, err
	}
	if h.UncleHash != types.EmptyUncleHash {
		return nil, fmt.Errorf("private post-merge block has nonempty ommers")
	}
	if h.WithdrawalsHash == nil || types.DeriveSha(types.Withdrawals(withdrawals), trie.NewStackTrie(nil)) != *h.WithdrawalsHash {
		return nil, fmt.Errorf("withdrawals do not match the committed root")
	}
	var reported struct {
		Transactions []common.Hash   `json:"transactions"`
		Witnesses    []hexutil.Bytes `json:"dependencyWitnesses"`
	}
	if err := json.Unmarshal(raw, &reported); err != nil {
		return nil, err
	}
	if len(reported.Transactions) != len(wires) || len(reported.Witnesses) != 0 {
		return nil, fmt.Errorf("private block transaction identities or witness layout unavailable")
	}
	txs := make([]rlp.RawValue, len(wires))
	opaque := make([]hexutil.Bytes, len(wires))
	for i, wire := range wires {
		id, err := TransactionID(profile, wire)
		if err != nil {
			return nil, err
		}
		if id != reported.Transactions[i] {
			return nil, fmt.Errorf("reported transaction identity differs at index%d", i)
		}
		opaque[i] = wire
		if wire[0] >= 0xc0 {
			txs[i] = rlp.RawValue(wire)
		} else {
			txs[i], err = rlp.EncodeToBytes(wire)
			if err != nil {
				return nil, err
			}
		}
	}
	base, err := rlp.EncodeToBytes(&h)
	if err != nil {
		return nil, err
	}
	header, err := PrivateHeaderRLP(base, a)
	if err != nil {
		return nil, err
	}
	// EIP-2718 typed byte strings and EIP-4895 withdrawal position are retained.
	encoded, err := rlp.EncodeToBytes(struct {
		Header       rlp.RawValue
		Transactions []rlp.RawValue
		Uncles       []rlp.RawValue
		Withdrawals  []*types.Withdrawal
	}{header, txs, []rlp.RawValue{}, withdrawals})
	if err != nil {
		return nil, err
	}
	fields := map[string]json.RawMessage{}
	if err = json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	for k, v := range map[string]any{"consensusProfile": profile, "transactions": reported.Transactions, "rawTransactions": opaque, "dependencyProof": hexutil.Bytes(proof), "uncles": []common.Hash{}, "withdrawals": withdrawals, "size": hexutil.Uint64(len(encoded))} {
		b, e := json.Marshal(v)
		if e != nil {
			return nil, e
		}
		fields[k] = b
	}
	return &BlockExport{RLP: encoded, JSON: fields}, nil
}
