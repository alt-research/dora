package txindexer

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethpandaops/dora/pqc"
	"github.com/stretchr/testify/require"
)

// Full RPC transaction objects from public-01, in block and transaction order.
// Neither a wallet nor a running RPC endpoint is needed to replay them.
func public01Transactions(t *testing.T) []json.RawMessage {
	t.Helper()
	data, err := os.ReadFile("testdata/public-01-17773-17781.json")
	require.NoError(t, err)
	var rows []json.RawMessage
	require.NoError(t, json.Unmarshal(data, &rows))
	require.Len(t, rows, 32)
	return rows
}

func TestPublic01FrameIDs(t *testing.T) {
	blocks := []common.Hash{
		common.HexToHash("0x3fdedc20c247e8d4c66f9906ff5a0afc3fa836eef8b5bfa239aa429c49af6b60"),
		common.HexToHash("0x928a19313f232dbd15aced5febff5a6f13405123ff6ec7207fced51cc8ade3c2"),
	}
	for i, raw := range public01Transactions(t) {
		var row struct {
			BlockHash, Hash  common.Hash
			TransactionIndex hexutil.Uint64
		}
		require.NoError(t, json.Unmarshal(raw, &row))
		require.Equal(t, blocks[i/16], row.BlockHash)
		require.Equal(t, i%16, int(row.TransactionIndex))
		tx, mismatch, err := decodeBlockTransaction(pqc.PublicProfile, raw)
		require.NoError(t, err)
		require.Equal(t, row.Hash, tx.Hash())
		require.Zero(t, mismatch, "transaction %d", i)
		// The same presentation data must not select RC3 on other chains.
		_, generic, err := decodeBlockTransaction(pqc.NativeProfile, raw)
		require.NoError(t, err)
		require.NotZero(t, generic)
	}
}

func TestPublic01FrameMismatchAndIncompleteRPC(t *testing.T) {
	raw := public01Transactions(t)[0]
	var row map[string]any
	require.NoError(t, json.Unmarshal(raw, &row))
	original := common.HexToHash(row["hash"].(string))
	reported := common.HexToHash("0x1234")
	row["hash"] = reported
	check := func() (common.Hash, error) {
		data, err := json.Marshal(row)
		require.NoError(t, err)
		tx, derived, err := decodeBlockTransaction(pqc.PublicProfile, data)
		require.NotNil(t, tx)
		require.Equal(t, reported, tx.Hash())
		return derived, err
	}
	derived, err := check()
	require.NoError(t, err)
	require.Equal(t, original, derived)
	frames := row["frames"].([]any)
	verify := frames[1].(map[string]any)
	verify["target"] = common.Address{}
	changed, err := check()
	require.NoError(t, err)
	require.NotEqual(t, original, changed)
	require.NotZero(t, changed)
	delete(verify, "target")
	derived, err = check()
	require.Error(t, err)
	require.Zero(t, derived)
	verify["target"] = nil
	delete(row, "nonceKeys")
	_, err = check()
	require.Error(t, err)
}

func TestPublic01OrdinaryHashChecks(t *testing.T) {
	tx, derived, err := decodeBlockTransaction(pqc.PublicProfile, creationTx("null"))
	require.NoError(t, err)
	require.Equal(t, creationTxHash, tx.Hash().Hex())
	require.Zero(t, derived)
	tx, derived, err = decodeBlockTransaction(pqc.PublicProfile, creationTx(`"0x0000000000000000000000000000000000000000"`))
	require.NoError(t, err)
	require.Equal(t, creationTxHash, tx.Hash().Hex())
	require.NotZero(t, derived)
}
