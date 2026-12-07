package pqc

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

type fixture struct {
	Profile      string          `json:"profile"`
	Header       json.RawMessage `json:"header"`
	Proof        string          `json:"proof"`
	Transactions []string        `json:"transactions"`
	Originals    []string        `json:"originals"`
	Claims       []Claim         `json:"claims"`
}

func load(t *testing.T, name string) *fixture {
	t.Helper()
	raw, e := os.ReadFile("testdata/private-" + name + ".json")
	if e != nil {
		t.Fatal(e)
	}
	var f fixture
	if e = json.Unmarshal(raw, &f); e != nil {
		t.Fatal(e)
	}
	return &f
}
func raw(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func wires(t *testing.T, s []string) [][]byte {
	out := make([][]byte, len(s))
	for i, v := range s {
		out[i] = raw(t, v)
	}
	return out
}
func headerHash(t *testing.T, f *fixture, a *Aggregation) common.Hash {
	t.Helper()
	var h types.Header
	if e := json.Unmarshal(f.Header, &h); e != nil {
		t.Fatal(e)
	}
	encoded, e := rlp.EncodeToBytes(&h)
	if e != nil {
		t.Fatal(e)
	}
	hash, e := PrivateHeaderHash(encoded, a)
	if e != nil {
		t.Fatal(e)
	}
	return hash
}
func expected(t *testing.T, f *fixture) struct {
	Hash, DependencyProofHash, BlockDepsHash string
	Transactions                             []string
} {
	t.Helper()
	var h struct {
		Hash, DependencyProofHash, BlockDepsHash string
		Transactions                             []string
	}
	if e := json.Unmarshal(f.Header, &h); e != nil {
		t.Fatal(e)
	}
	return h
}

func TestRetainedRealAggregateAndUnchangedPrivateCommitments(t *testing.T) {
	f := load(t, "aggregate")
	a := Analyze(f.Profile, wires(t, f.Transactions), raw(t, f.Proof))
	h := expected(t, f)
	if a.Error != "" || a.Status != "aggregate" || a.ClaimCount != 3 || a.StrippedCount != 3 || a.InlineCount != 0 || a.ProofBytes != 159920 {
		t.Fatalf("actual aggregation differs: %+v", a)
	}
	if a.ProofHash != h.DependencyProofHash || a.DependenciesHash != h.BlockDepsHash || headerHash(t, f, a).Hex() != h.Hash {
		t.Fatal("unchanged independent actual header commitments differ")
	}
	for i, tx := range a.Transactions {
		if tx.Hash != h.Transactions[i] || len(tx.Declarations) != 1 {
			t.Fatalf("private transaction identity changed: %+v", tx)
		}
		d := tx.Declarations[0]
		if !d.UsesSignatureHash || d.Message != tx.Hash || d.EncodedMessage != "0x"+strings.Repeat("00", 32) || !d.AggregateCoverage || d.SignatureBytes != 7740 {
			t.Fatalf("declaration differs: %+v", d)
		}
	}
	if len(a.Claims) != len(f.Claims) {
		t.Fatal("claim inventory changed")
	}
	for i, c := range a.Claims {
		if *c != f.Claims[i] {
			t.Fatalf("exact claim %d differs", i)
		}
	}
}

func TestFullAndStrippedKeepSameSignatureHashButDifferentCoverage(t *testing.T) {
	f := load(t, "aggregate")
	full := Analyze(f.Profile, wires(t, f.Originals), nil)
	stripped := Analyze(f.Profile, wires(t, f.Transactions), raw(t, f.Proof))
	if full.Status != "inline" || full.InlineCount != 3 || full.ClaimCount != 0 || full.StrippedCount != 0 {
		t.Fatalf("inline misrepresented as aggregation: %+v", full)
	}
	for i, tx := range full.Transactions {
		if tx.Hash != stripped.Transactions[i].Hash || tx.WireBytes <= stripped.Transactions[i].WireBytes {
			t.Fatal("shared ID or actual wire sizes differ")
		}
		if tx.Declarations[0].AggregateCoverage {
			t.Fatal("full witnesses falsely have aggregate coverage")
		}
	}
	a := Analyze(f.Profile, wires(t, f.Originals), raw(t, f.Proof))
	if a.Status != "inconsistent" {
		t.Fatal("unneeded opaque proof was accepted as coverage")
	}
}

func TestRetainedRealInlineHeaderIsPreserved(t *testing.T) {
	f := load(t, "inline")
	a := Analyze(f.Profile, wires(t, f.Transactions), nil)
	h := expected(t, f)
	if a.Status != "inline" || a.ProofBytes != 0 || a.ClaimCount != 0 || a.InlineCount != 3 {
		t.Fatalf("real fallback differs: %+v", a)
	}
	if a.ProofHash != h.DependencyProofHash || a.DependenciesHash != h.BlockDepsHash || headerHash(t, f, a).Hex() != h.Hash {
		t.Fatal("inline fallback header changed")
	}
}

func TestCorruptionCannotKeepHeaderBindingAndMissingDataIsNotEmptyCoverage(t *testing.T) {
	f := load(t, "aggregate")
	proof := raw(t, f.Proof)
	proof[0] ^= 1
	a := Analyze(f.Profile, wires(t, f.Transactions), proof)
	if headerHash(t, f, a).Hex() == expected(t, f).Hash {
		t.Fatal("changed proof retained the committed header")
	}
	a = Analyze(f.Profile, wires(t, f.Transactions), nil)
	if a.Status != "proof_unavailable" || a.ClaimCount != 3 || a.ProofHash != "" {
		t.Fatal("missing proof presented as an empty verified proof")
	}
	if _, e := PrivateHeaderHash(nil, a); e == nil {
		t.Fatal("unavailable required proof yielded a header binding")
	}
}

func TestUnsupportedMalformedAndOversizedDataAreExplicit(t *testing.T) {
	f := load(t, "aggregate")
	for _, profile := range []string{"", "mainnet", "dependency-mode5"} {
		a := Analyze(profile, wires(t, f.Transactions), raw(t, f.Proof))
		if a.Supported || a.Status != "unsupported" || a.ClaimCount != 0 {
			t.Fatal("another profile interpreted as private wire")
		}
	}
	for _, wire := range [][]byte{{6, 0xc0}, {6, 0xff}, {}} {
		a := Analyze(PrivateProfile, [][]byte{wire}, nil)
		if a.Status != "unsupported" || a.DependenciesHash != "" {
			t.Fatal("malformed data produced trusted derived commitments")
		}
	}
	if a := Analyze(PrivateProfile, nil, make([]byte, MaxProofBytes+1)); a.Status != "inconsistent" {
		t.Fatal("oversized proof not bounded")
	}
	a := Analyze(PrivateProfile, nil, nil)
	if a.Status != "no_dependencies" || a.ClaimCount != 0 {
		t.Fatal("empty block incorrectly classified as fallback or aggregate")
	}
}

func TestPartialDecodeDoesNotExposeUnresolvedClaims(t *testing.T) {
	f := load(t, "aggregate")
	var fields []rlp.RawValue
	if e := rlp.DecodeBytes(raw(t, f.Transactions[0])[1:], &fields); e != nil {
		t.Fatal(e)
	}
	var frames []rlp.RawValue
	if e := rlp.DecodeBytes(fields[3], &frames); e != nil {
		t.Fatal(e)
	}
	frames = append(frames, rlp.RawValue{0xc0})
	fields[3], _ = rlp.EncodeToBytes(frames)
	bad, _ := rlp.EncodeToBytes(fields)
	a := Analyze(f.Profile, [][]byte{append([]byte{6}, bad...)}, raw(t, f.Proof))
	if a.Status != "unsupported" || a.DeclarationCount != 0 || a.ClaimCount != 0 || len(a.Transactions) != 1 || len(a.Transactions[0].Declarations) != 0 {
		t.Fatal("partial decoding exposed unresolved claim facts")
	}
}

func TestPresentationRowsAreBoundedWithoutLosingTotals(t *testing.T) {
	f := load(t, "aggregate")
	input := make([][]byte, maxRows+3)
	for i := range input {
		input[i] = raw(t, f.Transactions[0])
	}
	a := Analyze(f.Profile, input, raw(t, f.Proof))
	if !a.RowsLimited || len(a.Transactions) != maxRows || a.TransactionCount != maxRows+3 || a.DeclarationCount != maxRows+3 || a.ClaimCount != 1 {
		t.Fatal("display limit changed actual totals or dependency deduplication")
	}
}
