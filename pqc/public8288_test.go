package pqc

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/stretchr/testify/require"
)

func fixtureRC3(t *testing.T, name string) []byte {
	t.Helper()
	b, e := os.ReadFile("testdata/rc3/" + name)
	require.NoError(t, e)
	return b
}

func TestRC3PinnedVectors(t *testing.T) {
	var v struct {
		Cases []struct {
			Name, Wire, Hash40 string
			ID                 string `json:"tx_hash"`
			Deps               []string
		}
		Deps  string `json:"block_deps_hash"`
		Proof string `json:"dependency_proof_hash"`
	}
	require.NoError(t, json.Unmarshal(fixtureRC3(t, "vectors.json"), &v))
	var txs [][]byte
	for _, x := range v.Cases {
		wire := common.FromHex(x.Wire)
		tx, err := decodeProfileTransaction(PublicProfile, wire)
		require.NoError(t, err, x.Name)
		require.Equal(t, common.HexToHash(x.ID).Hex(), tx.Hash, x.Name)
		require.Equal(t, hexutil.Encode(common.FromHex(x.Hash40)[:32]), tx.SignatureHash)
		actual := map[string]bool{}
		for _, d := range tx.Declarations {
			if d.Witness == "aggregate" {
				actual[hexutil.Encode([]byte(publicRow(d)))] = true
			}
		}
		require.Len(t, actual, len(x.Deps))
		for _, dep := range x.Deps {
			require.True(t, actual[hexutil.Encode(common.FromHex(dep))])
		}
		display, err := DecodeDisplayTransaction(PublicProfile, wire)
		require.NoError(t, err)
		require.Equal(t, tx.Hash, display.Hash().Hex())
		require.Equal(t, tx.NonceSeq, display.Nonce())
		txs = append(txs, wire)
	}
	require.Len(t, txs, 7)
	var large [][]byte
	for range maxRows {
		large = append(large, txs[0])
	}
	large = append(large, txs[6])
	id, err := TransactionID(PublicProfile, txs[6])
	require.NoError(t, err)
	limited := Analyze(PublicProfile, large, nil)
	selected := AnalyzeForTransaction(PublicProfile, large, nil, id.Hex())
	require.True(t, selected.RowsLimited)
	require.Len(t, limited.Transactions, maxRows)
	require.Len(t, selected.Transactions, maxRows+1)
	require.Equal(t, id.Hex(), selected.Transactions[maxRows].Hash)
	require.Equal(t, limited.DependenciesHash, selected.DependenciesHash)
	proof := fixtureRC3(t, "v6.proof")
	a := Analyze(PublicProfile, txs, proof)
	require.Equal(t, "aggregate", a.Status, a.Error)
	require.Equal(t, uint64(19), a.DependencyCount)
	require.Equal(t, uint64(16), a.ClaimCount)
	require.Equal(t, uint64(2), a.InlineCount)
	require.Equal(t, common.HexToHash(v.Deps).Hex(), a.DependenciesHash)
	require.Equal(t, common.HexToHash(v.Proof).Hex(), a.ProofHash)
	require.Equal(t, int64(16*5646-len(proof)), a.ProofDeltaBytes)
	require.Len(t, a.Claims[0].Key, 74)
	require.False(t, IsNativeProfile(PublicProfile))
	require.Equal(t, "proof_unavailable", Analyze(PublicProfile, txs, nil).Status)
	require.Equal(t, "inline", Analyze(PublicProfile, txs[:2], []byte{}).Status)
	require.Equal(t, "unsupported", Analyze(NativeProfile, txs, proof).Status)
	require.Equal(t, "inconsistent", Analyze(PublicProfile, nil, proof).Status)
	require.Equal(t, "inconsistent", Analyze(PublicProfile, txs, make([]byte, MaxProofBytes+1)).Status)
}

func TestRC3Public01Finalized(t *testing.T) {
	for _, name := range []string{"public-01-11607.json", "public-01-11951.json", "public-01-14423.json"} {
		t.Run(name, func(t *testing.T) {
			var b struct {
				Header json.RawMessage
				Wires  []hexutil.Bytes
			}
			require.NoError(t, json.Unmarshal(fixtureRC3(t, name), &b))
			var h struct {
				Hash, BlockDepsHash, TransactionsRoot, DependencyProofHash common.Hash
				Transactions                                               []common.Hash
			}
			require.NoError(t, json.Unmarshal(b.Header, &h))
			require.Len(t, b.Wires, 16)
			var txs [][]byte
			for i, w := range b.Wires {
				id, err := TransactionID(PublicProfile, w)
				require.NoError(t, err)
				require.Equal(t, h.Transactions[i], id)
				display, err := DecodeDisplayTransaction(PublicProfile, w)
				require.NoError(t, err)
				require.Equal(t, id, display.Hash())
				txs = append(txs, w)
			}
			a := Analyze(PublicProfile, txs, nil)
			require.Equal(t, "proof_unavailable", a.Status)
			require.Equal(t, h.BlockDepsHash.Hex(), a.DependenciesHash)
			require.Equal(t, h.TransactionsRoot, types.DeriveSha(wireTransactions(txs), trie.NewStackTrie(nil)))
			// Reconstruct the header using the published commitment. Never treat the
			// hash as evidence that proof bytes have been retrieved or verified.
			var header types.Header
			require.NoError(t, json.Unmarshal(b.Header, &header))
			raw, err := rlp.EncodeToBytes(&header)
			require.NoError(t, err)
			copyOfA := *a
			copyOfA.ProofHash = h.DependencyProofHash.Hex()
			id, err := PrivateHeaderHash(raw, &copyOfA)
			require.NoError(t, err)
			require.Equal(t, h.Hash, id)
			require.Equal(t, "unavailable", BindHeader(b.Header, h.Hash, h.Hash, txs, a).Status)
			require.Empty(t, a.ProofHash)
		})
	}
}

func TestRC3Malformed(t *testing.T) {
	var b struct{ Wires []hexutil.Bytes }
	require.NoError(t, json.Unmarshal(fixtureRC3(t, "public-01-11607.json"), &b))
	for _, change := range []func(*NativeFrame){
		func(f *NativeFrame) { f.Data = append(f.Data, make([]byte, 6)...) },
		func(f *NativeFrame) { f.Data[20] = 32 },
		func(f *NativeFrame) { f.Data[19]++ },
		func(f *NativeFrame) { clear(f.Data[22:58]) },
		func(f *NativeFrame) { f.Limits.Execution++ },
		func(f *NativeFrame) { f.Flags = 4 },
	} {
		var fields, frames []rlp.RawValue
		require.NoError(t, rlp.DecodeBytes(b.Wires[0][1:], &fields))
		require.NoError(t, rlp.DecodeBytes(fields[4], &frames))
		var f NativeFrame
		require.NoError(t, rlp.DecodeBytes(frames[0], &f))
		change(&f)
		frames[0], _ = rlp.EncodeToBytes(f)
		fields[4], _ = rlp.EncodeToBytes(frames)
		wire, _ := rlp.EncodeToBytes(fields)
		wire = append([]byte{6}, wire...)
		_, err := TransactionID(PublicProfile, wire)
		require.Error(t, err)
	}
	// Distinct 36-byte keys with identical suffixes must survive deduplication.
	one := &Declaration{Key: hexutil.Encode(make([]byte, 36)), Message: crypto.Keccak256Hash(nil).Hex()}
	two := *one
	two.Key = "0xff" + one.Key[4:]
	require.NotEqual(t, publicRow(one), publicRow(&two))
}

func TestRC3SummaryCrossCheck(t *testing.T) {
	proof := []byte{1}
	deps := make([]byte, dependencyWidth)
	hash := common.HexToHash("0x1234")
	a := &Aggregation{Profile: PublicProfile, ProofHash: crypto.Keccak256Hash(proof).Hex(), DependenciesHash: crypto.Keccak256Hash(deps).Hex(), DependencyCount: 2, ClaimCount: 1, ProofBytes: 1}
	row := map[string]any{"blockHash": hash, "blockNumber": "0xc", "profile": PublicProfile, "blockDepsHash": a.DependenciesHash, "dependencyProofHash": a.ProofHash, "proofAvailable": true, "uniqueClaims": "0x1", "declarations": "0x2", "inlineProofs": "0x0", "dependencies": hexutil.Encode(deps), "proofBytes": "0x1"}
	check := func(want string) {
		b, err := json.Marshal(row)
		require.NoError(t, err)
		require.Equal(t, want, CheckPublicSummary(b, hash, 12, a))
	}
	check("match")
	for k, bad := range map[string]any{"blockHash": common.Hash{}, "profile": NativeProfile, "declarations": "0x1", "proofBytes": "0x2", "dependencies": "0x", "uniqueClaims": "0x2", "blockNumber": "0xd", "dependencyProofHash": common.Hash{}, "inlineProofs": nil} {
		old := row[k]
		row[k] = bad
		check("mismatch")
		row[k] = old
	}
	row["proofAvailable"] = false
	delete(row, "proofBytes")
	check("unavailable")
	require.Equal(t, "unavailable", CheckPublicSummary(nil, hash, 12, a))
}

// This is a synthetic block. Only the base header layout comes from public-01.
// The proof and mixed transactions come from the cross-client P0 vector.
func TestRC3ExportMixedBlock(t *testing.T) {
	var example struct{ Header types.Header }
	require.NoError(t, json.Unmarshal(fixtureRC3(t, "public-01-11607.json"), &example))
	var v struct {
		Cases []struct {
			Wire string
			ID   string `json:"tx_hash"`
		}
	}
	require.NoError(t, json.Unmarshal(fixtureRC3(t, "vectors.json"), &v))
	var wires [][]byte
	var ids []common.Hash
	for _, c := range v.Cases {
		wires = append(wires, common.FromHex(c.Wire))
		ids = append(ids, common.HexToHash(c.ID))
	}
	proof := fixtureRC3(t, "v6.proof")
	a := Analyze(PublicProfile, wires, proof)
	h := &example.Header
	h.TxHash = types.DeriveSha(wireTransactions(wires), trie.NewStackTrie(nil))
	base, err := rlp.EncodeToBytes(h)
	require.NoError(t, err)
	id, err := PrivateHeaderHash(base, a)
	require.NoError(t, err)
	raw, err := json.Marshal(h)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	fields["hash"] = id
	fields["blockDepsHash"] = a.DependenciesHash
	fields["dependencyProofHash"] = a.ProofHash
	fields["transactions"] = ids
	raw, err = json.Marshal(fields)
	require.NoError(t, err)
	export, err := BuildBlockExport(PublicProfile, raw, id, id, wires, proof, []*types.Withdrawal{})
	require.NoError(t, err)
	var size hexutil.Uint64
	require.NoError(t, json.Unmarshal(export.JSON["size"], &size))
	require.Equal(t, len(export.RLP), int(size))
	require.Less(t, len(export.RLP), len(proof))
	var retained hexutil.Bytes
	require.NoError(t, json.Unmarshal(export.JSON["dependencyProof"], &retained))
	require.Equal(t, proof, []byte(retained))
	proof[len(proof)-1] ^= 1
	_, err = BuildBlockExport(PublicProfile, raw, id, id, wires, proof, nil)
	require.ErrorContains(t, err, "proof hash")
}
