package pqc

import (
	"bytes"

	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/stretchr/testify/require"
)

func TestNativeLatest8141UnchangedUpstreamIdentityVectors(t *testing.T) {
	data, err := os.ReadFile("testdata/eip8141-d44d2fd4.json")
	require.NoError(t, err)
	var vectors []struct{ Name, RawTransaction, SigHash, TxHash string }
	require.NoError(t, json.Unmarshal(data, &vectors))
	require.Len(t, vectors, 5)
	for _, v := range vectors {
		t.Run(v.Name, func(t *testing.T) {
			tx, err := decodeNativeTransaction(common.FromHex(v.RawTransaction))
			require.NoError(t, err)
			require.Equal(t, v.SigHash, tx.SignatureHash)
			require.Equal(t, v.TxHash, tx.Hash)
			id, err := TransactionID(NativeProfile, common.FromHex(v.RawTransaction))
			require.NoError(t, err)
			require.Equal(t, v.TxHash, id.Hex())
		})
	}
}

func TestNativeMode5ExactIndependentVectors(t *testing.T) {
	data, err := os.ReadFile("testdata/dependency8288-independent.json")
	require.NoError(t, err)
	var manifest struct {
		Cases []struct {
			Wire                 string `json:"wire"`
			SigningHash          string `json:"signing_hash"`
			TransactionHash      string `json:"transaction_hash"`
			DistinctDependencies uint64 `json:"distinct_dependencies"`
		}
	}
	require.NoError(t, json.Unmarshal(data, &manifest))
	require.Len(t, manifest.Cases, 6)
	for _, v := range manifest.Cases {
		wire := common.FromHex(v.Wire)
		tx, err := decodeNativeTransaction(wire)
		require.NoError(t, err)
		require.Equal(t, v.SigningHash, tx.SignatureHash)
		require.Equal(t, v.TransactionHash, tx.Hash)
		a := Analyze(NativeBaseProfile, [][]byte{wire}, []byte{1, 2, 3})
		require.Empty(t, a.Error)
		require.Equal(t, "aggregate", a.Status)
		require.Equal(t, v.DistinctDependencies, a.ClaimCount)
		expected := crypto.Keccak256Hash(append(bytes.Repeat([]byte{0x42}, 32), common.FromHex(v.SigningHash)...))
		require.Equal(t, expected.Hex(), a.DependenciesHash)
	}
	// Sorting must use key/message, and explicit messages must not become tx IDs.
	triple := func(key, message byte) []byte {
		out := make([]byte, 96)
		out[31] = 0x10
		copy(out[32:64], bytes.Repeat([]byte{message}, 32))
		copy(out[64:], bytes.Repeat([]byte{key}, 32))
		return out
	}
	frames := []any{[]any{uint8(5), uint64(0), []byte{}, []uint64{6000, 0}, uint64(0), append(triple(2, 1), triple(1, 2)...)}, []any{uint8(1), uint64(3), []byte{}, []uint64{10000, 0}, uint64(0), []byte{}}}
	payload, err := rlp.EncodeToBytes([]any{uint64(1337), []uint64{1, 257}, uint64(3), bytes.Repeat([]byte{0x11}, 20), frames, []uint64{1000000000, 1}, []any{}})
	require.NoError(t, err)
	wire := append([]byte{6}, payload...)
	a := Analyze(NativeProfile, [][]byte{wire}, []byte{1})
	require.Equal(t, "aggregate", a.Status)
	require.Len(t, a.Claims, 2)
	require.Equal(t, hexData(bytes.Repeat([]byte{1}, 32)), a.Claims[0].Key)
	preimage := append(bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)...)
	preimage = append(preimage, bytes.Repeat([]byte{2}, 32)...)
	preimage = append(preimage, bytes.Repeat([]byte{1}, 32)...)
	require.Equal(t, crypto.Keccak256Hash(preimage).Hex(), a.DependenciesHash)
	require.Equal(t, []string{"0x1", "0x101"}, a.Transactions[0].NonceKeys)
	require.Equal(t, uint64(3), a.Transactions[0].NonceSeq)
}

func TestNativeMode5MalformedAndMissingProofAreExplicit(t *testing.T) {
	var manifest struct{ Cases []struct{ Wire string } }
	data, err := os.ReadFile("testdata/dependency8288-independent.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &manifest))
	wire := common.FromHex(manifest.Cases[0].Wire)
	require.Equal(t, "unsupported", Analyze(NativeProfile, [][]byte{wire}, []byte{1}).Status, "current genesis cannot silently accept the older six-field envelope")
	require.Equal(t, "proof_unavailable", Analyze(NativeBaseProfile, [][]byte{wire}, nil).Status)
	require.Equal(t, "unsupported", Analyze("unknown", [][]byte{wire}, []byte{1}).Status)
	for _, index := range []int{0, 31} {
		var fields []rlp.RawValue
		require.NoError(t, rlp.DecodeBytes(wire[1:], &fields))
		var frames []rlp.RawValue
		require.NoError(t, rlp.DecodeBytes(fields[3], &frames))
		var frame []rlp.RawValue
		require.NoError(t, rlp.DecodeBytes(frames[0], &frame))
		var triple []byte
		require.NoError(t, rlp.DecodeBytes(frame[5], &triple))
		if index == 0 {
			triple[0] = 1
		} else {
			triple[31] = 0x11
		}
		frame[5], err = rlp.EncodeToBytes(triple)
		require.NoError(t, err)
		frames[0], err = rlp.EncodeToBytes(frame)
		require.NoError(t, err)
		fields[3], err = rlp.EncodeToBytes(frames)
		require.NoError(t, err)
		encoded, err := rlp.EncodeToBytes(fields)
		require.NoError(t, err)
		bad := Analyze(NativeProfile, [][]byte{append([]byte{6}, encoded...)}, []byte{1})
		require.Equal(t, "unsupported", bad.Status)
		require.NotEmpty(t, bad.Error)
	}
}
