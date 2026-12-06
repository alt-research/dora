package txindexer

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	exerpc "github.com/ethpandaops/dora/clients/execution/rpc"
	"github.com/ethpandaops/spamoor/txtypes"
	"github.com/stretchr/testify/require"
)

func TestActualPrivatePQFrameKeepsIdentitySenderAndReceiptFrames(t *testing.T) {
	raw, err := os.ReadFile("testdata/eth2030-private-frame-rpc.json")
	require.NoError(t, err)
	tx, _, err := decodeBlockTransaction(raw)
	require.NoError(t, err)
	require.Equal(t, common.HexToHash("0xf6bcb9967b8966cf85b839f56354fcedfda493234fa397508d38ae1a6874e3ff"), tx.Hash())
	sender, err := tx.From(tx.ChainId())
	require.NoError(t, err)
	require.Equal(t, common.HexToAddress("0x9bd33fe4ad6ae9d7aed35fda82dd3c7a5cf601d4"), sender)
	frame, ok := tx.Inner().(*txtypes.FrameTx)
	require.True(t, ok, "private fee spelling must not turn a decoded Frame into a generic unknown transaction")
	require.Equal(t, uint64(0), frame.NonceSeq)
	require.Equal(t, uint64(1000000000), frame.Fees.MaxFee.Uint64())
	rawReceipt, err := os.ReadFile("testdata/eth2030-private-frame-receipt.json")
	require.NoError(t, err)
	receipt, err := exerpc.DecodeReportedReceipt(rawReceipt)
	require.NoError(t, err)
	require.Equal(t, tx.Hash(), receipt.TxHash)
	require.NotNil(t, receipt.FrameExtra())
	require.Len(t, receipt.FrameExtra().Frames, len(frame.Frames))
	require.Equal(t, uint64(0x33f4), receipt.FrameExtra().Frames[0].ExecutionGas)
	require.False(t, missingFrameResults([]*txtypes.Transaction{tx}, []*txtypes.Receipt{receipt}))
	ctx := newTxTestContext()
	_, err = ctx.processTransaction(tx, receipt, nil, nil)
	require.NoError(t, err)
	require.Len(t, ctx.txResults, 1)
}

func TestLegacyNativeAAReportedIdentityAndSenderSurvive(t *testing.T) {
	raw := json.RawMessage(`{"type":"0x5","hash":"0x1111111111111111111111111111111111111111111111111111111111111111","from":"0x2222222222222222222222222222222222222222","nonce":"0x7","gas":"0x5208","gasPrice":"0x1","value":"0x0","input":"0x","to":null}`)
	tx, _, err := decodeBlockTransaction(raw)
	require.NoError(t, err)
	require.Equal(t, uint8(5), tx.Type())
	require.Equal(t, common.HexToHash("0x1111111111111111111111111111111111111111111111111111111111111111"), tx.Hash())
	sender, err := tx.From(tx.ChainId())
	require.NoError(t, err)
	require.Equal(t, common.HexToAddress("0x2222222222222222222222222222222222222222"), sender)
}
