package beacon

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethpandaops/dora/pqc"
	"github.com/stretchr/testify/require"
)

func TestNativeInclusionIdentityRetainsIndependentWitnessBoundVectors(t *testing.T) {
	raw, err := os.ReadFile("../../pqc/testdata/eip8141-d44d2fd4.json")
	require.NoError(t, err)
	var vectors []struct{ Name, RawTransaction, TxHash string }
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 5)
	for _, v := range vectors {
		t.Run(v.Name, func(t *testing.T) {
			wire := common.FromHex(v.RawTransaction)
			require.Equal(t, common.HexToHash(v.TxHash), common.Hash(InclusionListTxHashForProfile(pqc.NativeProfile, wire)))
			require.Equal(t, InclusionListTxHash(wire), InclusionListTxHashForProfile("", wire))
		})
	}
}
