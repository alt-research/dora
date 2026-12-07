package pqc

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

func TestPrivateBlockExportPreservesFrozenRootsWireAndSharedIDs(t *testing.T) {
	for _, kind := range []string{"aggregate", "inline"} {
		t.Run(kind, func(t *testing.T) {
			f := load(t, kind)
			wire := wires(t, f.Transactions)
			var expected struct {
				Hash         common.Hash         `json:"hash"`
				Transactions []common.Hash       `json:"transactions"`
				Withdrawals  []*types.Withdrawal `json:"withdrawals"`
			}
			if err := json.Unmarshal(f.Header, &expected); err != nil {
				t.Fatal(err)
			}
			body, err := BuildBlockExport(f.Profile, f.Header, expected.Hash, expected.Hash, wire, raw(t, f.Proof), expected.Withdrawals)
			if err != nil {
				t.Fatal(err)
			}
			var fields []rlp.RawValue
			if err = rlp.DecodeBytes(body.RLP, &fields); err != nil {
				t.Fatal(err)
			}
			if len(fields) != 4 || crypto.Keccak256Hash(fields[0]) != expected.Hash {
				t.Fatal("native header identity or body layout changed")
			}
			var header []rlp.RawValue
			if err = rlp.DecodeBytes(fields[0], &header); err != nil || len(header) != 25 {
				t.Fatalf("private header fields: %d %v", len(header), err)
			}
			var encoded [][]byte
			if err = rlp.DecodeBytes(fields[1], &encoded); err != nil {
				t.Fatal(err)
			}
			for i, tx := range encoded {
				if !bytes.Equal(tx, wire[i]) {
					t.Fatal("wire was reinterpreted")
				}
				for _, form := range [][]byte{tx, raw(t, f.Originals[i])} {
					id, e := TransactionID(f.Profile, form)
					if e != nil || id != expected.Transactions[i] {
						t.Fatalf("frozen full/stripped ID%d %s %v", i, id, e)
					}
				}
			}
			if _, err = BuildBlockExport("", f.Header, expected.Hash, expected.Hash, wire, raw(t, f.Proof), expected.Withdrawals); err == nil {
				t.Fatal("unselected private profile accepted")
			}
			if _, err = BuildBlockExport(f.Profile, f.Header, expected.Hash, expected.Hash, wire, raw(t, f.Proof), []*types.Withdrawal{{Index: 1, Amount: 1}}); err == nil {
				t.Fatal("changed withdrawals accepted")
			}
			var changed map[string]json.RawMessage
			_ = json.Unmarshal(f.Header, &changed)
			bad := append([]common.Hash{}, expected.Transactions...)
			bad[0] = common.Hash{1}
			changed["transactions"], _ = json.Marshal(bad)
			data, _ := json.Marshal(changed)
			if _, err = BuildBlockExport(f.Profile, data, expected.Hash, expected.Hash, wire, raw(t, f.Proof), expected.Withdrawals); err == nil {
				t.Fatal("RPC transaction identity was trusted without wire binding")
			}
		})
	}
}
