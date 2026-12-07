package pqc

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestHeaderBindingUsesActualWireAndBothPrivateCommitments(t *testing.T) {
	for _, kind := range []string{"aggregate", "inline"} {
		t.Run(kind, func(t *testing.T) {
			f := load(t, kind)
			wire := wires(t, f.Transactions)
			a := Analyze(f.Profile, wire, raw(t, f.Proof))
			var fields map[string]json.RawMessage
			if e := json.Unmarshal(f.Header, &fields); e != nil {
				t.Fatal(e)
			}
			var hash common.Hash
			if e := json.Unmarshal(fields["hash"], &hash); e != nil {
				t.Fatal(e)
			}
			good := BindHeader(f.Header, hash, hash, wire, a)
			if good.Status != "match" || good.HeaderHash != hash.Hex() {
				t.Fatalf("actual accepted header: %+v", good)
			}
			for _, field := range []string{"dependencyProofHash", "blockDepsHash", "hash", "stateRoot", "transactionsRoot"} {
				t.Run(field, func(t *testing.T) {
					saved := fields[field]
					fields[field] = json.RawMessage(`"0x` + strings.Repeat("aa", 32) + `"`)
					changed, _ := json.Marshal(fields)
					fields[field] = saved
					if got := BindHeader(changed, hash, hash, wire, a); got.Status == "match" {
						t.Fatalf("changed %s accepted", field)
					}
				})
			}
			for _, field := range []string{"dependencyProofHash", "blockDepsHash"} {
				saved := fields[field]
				delete(fields, field)
				changed, _ := json.Marshal(fields)
				fields[field] = saved
				if got := BindHeader(changed, hash, hash, wire, a); got.Status != "unavailable" {
					t.Fatalf("missing commitment: %+v", got)
				}
			}
			corrupted := wires(t, f.Transactions)
			corrupted[0][len(corrupted[0])-1] ^= 1
			if got := BindHeader(f.Header, hash, hash, corrupted, a); got.Status != "mismatch" || !strings.Contains(got.Error, "transaction root") {
				t.Fatalf("wire root mismatch lost: %+v", got)
			}
			if got := BindHeader(f.Header, hash, common.HexToHash("0x01"), wire, a); got.Status != "mismatch" {
				t.Fatalf("bid mismatch: %+v", got)
			}
		})
	}
}

func TestHeaderBindingCannotVerifyUnavailableProofOrUnknownProfile(t *testing.T) {
	f := load(t, "aggregate")
	wire := wires(t, f.Transactions)
	for _, a := range []*Aggregation{nil, Analyze("unknown", wire, raw(t, f.Proof)), Analyze(f.Profile, wire, nil)} {
		if got := BindHeader(f.Header, common.Hash{}, common.Hash{}, wire, a); got.Status != "unavailable" {
			t.Fatalf("unavailable accepted: %+v", got)
		}
	}
}
