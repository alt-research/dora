package db

import (
	"context"
	"encoding/hex"
	"testing"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestRetainedETHLogsCannotAppearAsERC20TokensTransfersOrBalances(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	emitter, err := hex.DecodeString(dbtypes.ETHTransferLogEmitterHex)
	require.NoError(t, err)
	genuine := make([]byte, 20)
	genuine[19] = 7
	var realID, oldFalseID uint64
	require.NoError(t, RunDBTransaction(func(tx *sqlx.Tx) error {
		var err error
		realID, err = InsertElToken(ctx, tx, &dbtypes.ElToken{Contract: genuine, TokenType: dbtypes.TokenTypeERC20, Symbol: "REAL", Decimals: 18})
		if err != nil {
			return err
		}
		oldFalseID, err = InsertElToken(ctx, tx, &dbtypes.ElToken{Contract: emitter, TokenType: dbtypes.TokenTypeERC20})
		if err != nil {
			return err
		}
		if err = InsertElTokenTransfers(ctx, tx, []*dbtypes.ElTokenTransfer{
			{TxUid: 77, TxIdx: 0, TokenID: realID, TokenType: dbtypes.TokenTypeERC20, FromID: 1, ToID: 2, Amount: 1, AmountRaw: []byte{1}},
			{TxUid: 77, TxIdx: 1, TokenID: oldFalseID, TokenType: dbtypes.TokenTypeERC20, FromID: 1, ToID: 2, Amount: 1, AmountRaw: []byte{1}},
		}); err != nil {
			return err
		}
		return InsertElBalances(ctx, tx, []*dbtypes.ElBalance{
			{AccountID: 1, TokenID: 0, Balance: 5, BalanceRaw: []byte{5}},
			{AccountID: 1, TokenID: realID, Balance: 2, BalanceRaw: []byte{2}},
			{AccountID: 1, TokenID: oldFalseID, Balance: 1, BalanceRaw: []byte{1}},
		})
	}))
	tokens, count, err := GetElTokensFiltered(ctx, 0, 50, nil)
	require.NoError(t, err)
	require.Equal(t, uint64(1), count)
	require.Len(t, tokens, 1)
	require.Equal(t, realID, tokens[0].ID)
	_, err = GetElTokenByContract(ctx, emitter)
	require.Error(t, err)
	transfers, more, err := GetElTokenTransfersFiltered(ctx, nil, 0, 0, 25)
	require.NoError(t, err)
	require.False(t, more)
	require.Len(t, transfers, 1)
	require.Equal(t, realID, transfers[0].TokenID)
	transfers, err = GetElTokenTransfersByTxUid(ctx, 77)
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	total, err := GetElTokenTransferCountByTxUid(ctx, 77)
	require.NoError(t, err)
	require.Equal(t, uint64(1), total)
	transfers, _, err = GetElTokenTransfersByAccount(ctx, 1, 0, nil, 0, 0, 25)
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	balances, total, err := GetElBalancesByAccountID(ctx, 1, 0, 50)
	require.NoError(t, err)
	require.Equal(t, uint64(2), total)
	for _, balance := range balances {
		require.NotEqual(t, oldFalseID, balance.TokenID)
	}
	// No cleanup/rewrite: originals remain available for independent history audits.
	var stored uint64
	require.NoError(t, ReaderDb.GetContext(ctx, &stored, "SELECT COUNT(*) FROM el_token_transfers"))
	require.Equal(t, uint64(2), stored)
	original, err := GetElTokenByID(ctx, oldFalseID)
	require.NoError(t, err)
	require.Equal(t, emitter, original.Contract)
}
