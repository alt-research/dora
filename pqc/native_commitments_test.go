package pqc

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
)

func TestNativePrivateHeaderAndOpaqueExportExactIndependentEncoding(t *testing.T) {
	data, err := os.ReadFile("testdata/native-header.json")
	require.NoError(t, err)
	var f fixture
	require.NoError(t, json.Unmarshal(data, &f))
	wire := wires(t, f.Transactions)
	proof := raw(t, f.Proof)
	a := Analyze(f.Profile, wire, proof)
	require.Equal(t, "aggregate", a.Status)
	require.Empty(t, a.Error)
	var header struct {
		Hash, BlockDepsHash, DependencyProofHash string
		Transactions                             []string
	}
	require.NoError(t, json.Unmarshal(f.Header, &header))
	expected := common.HexToHash(header.Hash)
	binding := BindHeader(f.Header, expected, expected, wire, a)
	require.Equal(t, "match", binding.Status, binding.Error)
	require.Equal(t, header.BlockDepsHash, a.DependenciesHash)
	require.Equal(t, header.DependencyProofHash, a.ProofHash)
	require.Equal(t, header.Transactions[0], a.Transactions[0].Hash)
	body, err := BuildBlockExport(f.Profile, f.Header, expected, expected, wire, proof, []*types.Withdrawal{})
	require.NoError(t, err)
	require.NotEmpty(t, body.RLP)
	require.JSONEq(t, `"`+f.Profile+`"`, string(body.JSON["consensusProfile"]))
	wrong := Analyze(PrivateProfile, wire, proof)
	require.NotEqual(t, "match", BindHeader(f.Header, expected, expected, wire, wrong).Status)
}
