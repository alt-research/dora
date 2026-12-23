package pqc

import (
	"bytes"
	"encoding/json"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
)

// Commitments describes independent hash checks. It is deliberately not named
// proof verification: only an EL's SDK verifier validates the aggregate signature.
type Commitments struct {
	PublicSummary    string `json:"public_summary,omitempty"`
	Status           string `json:"status"`
	Error            string `json:"error,omitempty"`
	Source           string `json:"source"`
	HeaderHash       string `json:"header_hash"`
	ProofHash        string `json:"committed_proof_hash"`
	DependenciesHash string `json:"committed_dependencies_hash"`
	TransactionsRoot string `json:"transactions_root"`
}

type wireTransactions [][]byte

func (t wireTransactions) Len() int                             { return len(t) }
func (t wireTransactions) EncodeIndex(i int, out *bytes.Buffer) { out.Write(t[i]) }

// BindHeader uses a configured EL's public header, checks its unchanged private
// 25-field hash against the retained envelope/bid, and binds the actual opaque
// transaction wire to its MPT root. Missing fields never become successful zeros.
func BindHeader(raw json.RawMessage, expected, bid common.Hash, wires [][]byte, a *Aggregation) *Commitments {
	c := &Commitments{Status: "unavailable"}
	if a == nil || !a.Supported || (a.Status != "aggregate" && a.Status != "inline" && a.Status != "no_dependencies") {
		c.Error = "Complete supported dependency material is unavailable"
		return c
	}
	var extra struct {
		Hash             *common.Hash `json:"hash"`
		ProofHash        *common.Hash `json:"dependencyProofHash"`
		DependenciesHash *common.Hash `json:"blockDepsHash"`
	}
	var h types.Header
	if err := json.Unmarshal(raw, &h); err != nil {
		c.Error = "Execution header could not be decoded"
		return c
	}
	if err := json.Unmarshal(raw, &extra); err != nil || extra.Hash == nil || extra.ProofHash == nil || extra.DependenciesHash == nil {
		c.Error = "Execution header has no complete dependency commitments"
		return c
	}
	c.ProofHash = extra.ProofHash.Hex()
	c.DependenciesHash = extra.DependenciesHash.Hex()
	c.TransactionsRoot = h.TxHash.Hex()
	base, err := rlp.EncodeToBytes(&h)
	if err != nil {
		c.Error = "Execution header could not be encoded"
		return c
	}
	hash, err := PrivateHeaderHash(base, a)
	if err != nil {
		c.Error = err.Error()
		return c
	}
	c.HeaderHash = hash.Hex()
	c.Status = "mismatch"
	switch {
	case *extra.Hash != expected || (bid != (common.Hash{}) && bid != expected):
		c.Error = "Reported execution header, payload and bid identities disagree"
	case *extra.ProofHash != common.HexToHash(a.ProofHash):
		c.Error = "Dependency proof hash does not match the execution header"
	case *extra.DependenciesHash != common.HexToHash(a.DependenciesHash):
		c.Error = "Derived dependency statement does not match the execution header"
	case hash != expected:
		c.Error = "Reconstructed 25-field header does not match the payload block hash"
	case types.DeriveSha(wireTransactions(wires), trie.NewStackTrie(nil)) != h.TxHash:
		c.Error = "Retained transaction wire does not match the header transaction root"
	default:
		c.Status = "match"
	}
	return c
}

// CheckPublicSummary compares the optional EL receipt to the independently
// decoded envelope. A missing method or pruned record cannot imply a match.
func CheckPublicSummary(raw json.RawMessage, expected common.Hash, number uint64, a *Aggregation) string {
	if len(raw) == 0 || string(raw) == "null" {
		return "unavailable"
	}
	var r struct {
		Profile                                                           string
		BlockHash, BlockDepsHash, DependencyProofHash                     common.Hash
		BlockNumber, UniqueClaims, Declarations, InlineProofs, ProofBytes *hexutil.Uint64
		ProofAvailable                                                    *bool
		Dependencies                                                      *hexutil.Bytes
	}
	if a == nil || a.Profile != PublicProfile || json.Unmarshal(raw, &r) != nil || r.Profile != PublicProfile || r.BlockHash != expected ||
		r.BlockNumber == nil || uint64(*r.BlockNumber) != number || r.ProofAvailable == nil ||
		r.UniqueClaims == nil || uint64(*r.UniqueClaims) != a.ClaimCount || r.Declarations == nil || uint64(*r.Declarations) != a.DependencyCount ||
		r.InlineProofs == nil || uint64(*r.InlineProofs) != a.InlineCount || r.Dependencies == nil ||
		uint64(len(*r.Dependencies)) != a.ClaimCount*dependencyWidth || crypto.Keccak256Hash(*r.Dependencies) != r.BlockDepsHash ||
		r.BlockDepsHash.Hex() != a.DependenciesHash || r.DependencyProofHash.Hex() != a.ProofHash {
		return "mismatch"
	}
	if !*r.ProofAvailable {
		return "unavailable"
	}
	if r.ProofBytes == nil || uint64(*r.ProofBytes) != a.ProofBytes {
		return "mismatch"
	}
	return "match"
}
