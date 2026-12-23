package txindexer

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	exerpc "github.com/ethpandaops/dora/clients/execution/rpc"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/spamoor/txtypes"
	"github.com/stretchr/testify/require"
)

func TestActualPrivatePQFrameKeepsIdentitySenderAndReceiptFrames(t *testing.T) {
	raw, err := os.ReadFile("testdata/eth2030-private-frame-rpc.json")
	require.NoError(t, err)
	tx, _, err := decodeBlockTransaction(pqc.PrivateProfile, raw)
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
	tx, _, err := decodeBlockTransaction(pqc.NativeProfile, raw)
	require.NoError(t, err)
	require.Equal(t, uint8(5), tx.Type())
	require.Equal(t, common.HexToHash("0x1111111111111111111111111111111111111111111111111111111111111111"), tx.Hash())
	sender, err := tx.From(tx.ChainId())
	require.NoError(t, err)
	require.Equal(t, common.HexToAddress("0x2222222222222222222222222222222222222222"), sender)
}

func TestActualMultiwalletPrivateFramePreservesNestedBudgets(t *testing.T) {
	raw, err := os.ReadFile("testdata/eth2030-multiwallet-frame-rpc.json")
	require.NoError(t, err)
	tx, _, err := decodeBlockTransaction(pqc.PrivateProfile, raw)
	require.NoError(t, err)
	frame, ok := tx.Inner().(*txtypes.FrameTx)
	require.True(t, ok)
	require.Len(t, frame.Frames, 6)
	require.Equal(t, uint64(0x33f4), frame.Frames[0].Limits.Execution)
	require.Equal(t, uint64(0x7530), frame.Frames[2].Limits.Execution)
	require.Equal(t, uint64(0x30d40), frame.Frames[2].Limits.State)
	require.Equal(t, uint64(0xf4240), frame.Frames[5].Limits.State)
	require.True(t, frame.UsesLegacyNonce())
	gas, private, err := exerpc.PrivateFrameGasLimit(raw)
	require.NoError(t, err)
	require.True(t, private)
	require.Equal(t, uint64(0x4d53aa), gas)
	require.Equal(t, common.HexToHash("0xd0c4015f49e512ee2fa1d11474d02b291856643374ad7aa03ab8c3ad45ac3750"), tx.Hash())
	rawReceipt, err := os.ReadFile("testdata/eth2030-multiwallet-frame-receipt.json")
	require.NoError(t, err)
	receipt, err := exerpc.DecodeReportedReceipt(rawReceipt)
	require.NoError(t, err)
	ctx := newTxTestContext()
	ctx.blockData.ReportedGasLimits = map[common.Hash]uint64{tx.Hash(): gas}
	_, err = ctx.processTransaction(tx, receipt, nil, nil)
	require.NoError(t, err)
	require.Equal(t, gas, ctx.txResults[0].transaction.GasLimit)
	require.Equal(t, uint64(0x22c6d2), ctx.txResults[0].transaction.GasUsed)
	require.Less(t, ctx.txResults[0].transaction.GasUsed, ctx.txResults[0].transaction.GasLimit)
}

func TestRC3Public01IndexReceipt(t *testing.T) {
	const sample = "../../../pqc/testdata/rc3/public-01-11607-"
	raw, err := os.ReadFile(sample + "transaction.json")
	require.NoError(t, err)
	tx, mismatch, err := decodeBlockTransaction(pqc.PublicProfile, raw)
	require.NoError(t, err)
	require.Zero(t, mismatch)
	require.Equal(t, common.HexToHash("0x090a8111b6b4fca0c2c7453bda16915d5c3eae29eac18cb310d535068697757a"), tx.Hash())
	frame, ok := tx.Inner().(*txtypes.FrameTx)
	require.True(t, ok)
	require.Equal(t, uint64(0x1600), frame.NonceSeq)
	require.Len(t, frame.Frames, 2)
	require.Equal(t, txtypes.FrameMode(5), frame.Frames[0].Mode)
	require.Len(t, frame.Frames[0].Data, 90)
	gas, present, err := exerpc.PrivateFrameGasLimit(raw)
	require.NoError(t, err)
	require.True(t, present)
	require.Equal(t, uint64(0x17a16), gas)
	rawReceipt, err := os.ReadFile(sample + "receipt.json")
	require.NoError(t, err)
	receipt, err := exerpc.DecodeReportedReceipt(rawReceipt)
	require.NoError(t, err)
	require.Equal(t, tx.Hash(), receipt.TxHash)
	require.Len(t, receipt.FrameExtra().Frames, 2)
	require.Equal(t, uint64(3000), receipt.FrameExtra().Frames[0].ExecutionGas)
	ctx := newTxTestContext()
	ctx.blockData.ReportedGasLimits = map[common.Hash]uint64{tx.Hash(): gas}
	_, err = ctx.processTransaction(tx, receipt, nil, nil)
	require.NoError(t, err)
	require.Equal(t, gas, ctx.txResults[0].transaction.GasLimit)
	require.Equal(t, uint64(0xc090), ctx.txResults[0].transaction.GasUsed)
}
