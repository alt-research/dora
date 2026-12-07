package txindexer

import (
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	exerpc "github.com/ethpandaops/dora/clients/execution/rpc"
	"github.com/ethpandaops/dora/dbtypes"
	"github.com/stretchr/testify/require"
)

func TestActualPrivateETHLogsRemainEventsWithoutCreatingERC20Assets(t *testing.T) {
	raw, err := os.ReadFile("testdata/eth2030-private-frame-receipt.json")
	require.NoError(t, err)
	receipt, err := exerpc.DecodeReportedReceipt(raw)
	require.NoError(t, err)
	require.NotEmpty(t, receipt.Logs)
	log := receipt.Logs[0]
	require.True(t, dbtypes.IsETHTransferLogEmitter(log.Address[:]))
	ctx := newTxTestContext()
	require.Empty(t, ctx.detectTokenTransfers(0, 0, log, nil))
	require.Empty(t, ctx.tokens)
	require.Empty(t, ctx.pendingTransfers, "must not duplicate native balance accounting")
	// A real ERC-20 with the same ABI still produces its token transfer.
	genuine := *log
	genuine.Address = common.HexToAddress("0x123456")
	require.Len(t, ctx.detectTokenTransfers(0, 0, &genuine, nil), 1)
}
