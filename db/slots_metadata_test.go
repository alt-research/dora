package db

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/ethpandaops/dora/dbtypes"
)

// The slot metadata columns are only known to the live indexer; a writer that
// cannot know them (the synchronizer) must not overwrite them.
func TestInsertSlotKeepsUnknownMetadata(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	root := []byte{0xaa, 0xbb}

	insert := func(slot *dbtypes.Slot) {
		t.Helper()
		require.NoError(t, RunDBTransaction(func(tx *sqlx.Tx) error {
			return InsertSlot(ctx, tx, slot)
		}))
	}
	read := func() *dbtypes.Slot {
		t.Helper()
		row := &dbtypes.Slot{}
		require.NoError(t, ReaderDb.GetContext(ctx, row, `SELECT slot, root, status, il_count, il_unsatisfied, proof_count FROM slots WHERE root = $1`, root))
		return row
	}

	// a first write of unknown values starts at zero
	insert(&dbtypes.Slot{Slot: 7, Root: root, Status: dbtypes.Canonical, IlCount: dbtypes.MetadataUnknown, IlUnsatisfied: dbtypes.MetadataUnknown, ProofCount: dbtypes.MetadataUnknown})
	row := read()
	require.Equal(t, int16(0), row.IlCount)
	require.Equal(t, int16(0), row.IlUnsatisfied)
	require.Equal(t, int16(0), row.ProofCount)

	// the live indexer writes the values, including the "not evaluated" verdict
	insert(&dbtypes.Slot{Slot: 7, Root: root, Status: dbtypes.Canonical, IlCount: 3, IlUnsatisfied: -1, ProofCount: 2})
	row = read()
	require.Equal(t, int16(3), row.IlCount)
	require.Equal(t, int16(-1), row.IlUnsatisfied)
	require.Equal(t, int16(2), row.ProofCount)

	// a resync keeps them while updating the rest of the row
	insert(&dbtypes.Slot{Slot: 7, Root: root, Status: dbtypes.Orphaned, IlCount: dbtypes.MetadataUnknown, IlUnsatisfied: dbtypes.MetadataUnknown, ProofCount: dbtypes.MetadataUnknown})
	row = read()
	require.Equal(t, dbtypes.Orphaned, row.Status)
	require.Equal(t, int16(3), row.IlCount)
	require.Equal(t, int16(-1), row.IlUnsatisfied)
	require.Equal(t, int16(2), row.ProofCount)

	// a missed slot row follows the same rule
	missed := func(count int16) {
		t.Helper()
		require.NoError(t, RunDBTransaction(func(tx *sqlx.Tx) error {
			return InsertMissingSlot(ctx, tx, &dbtypes.MissedSlot{Slot: 9, Proposer: 1, Status: dbtypes.Missing, IlCount: count})
		}))
	}
	readMissed := func() int16 {
		t.Helper()
		var count int16
		require.NoError(t, ReaderDb.GetContext(ctx, &count, `SELECT il_count FROM slots WHERE slot = 9 AND proposer = 1`))
		return count
	}
	missed(4)
	require.Equal(t, int16(4), readMissed())
	missed(dbtypes.MetadataUnknown)
	require.Equal(t, int16(4), readMissed())
}

// A block may be indexed before its payload is available. A later envelope or
// explicit rescan must fill in the execution fields, and a header-only write
// must not erase them. The root-specific row and live metadata remain intact.
func TestInsertSlotRepairsLateExecutionPayload(t *testing.T) {
	newTestDB(t)
	ctx := context.Background()
	root := []byte{0x84, 0x88}
	insert := func(slot *dbtypes.Slot) {
		t.Helper()
		require.NoError(t, RunDBTransaction(func(tx *sqlx.Tx) error { return InsertSlot(ctx, tx, slot) }))
	}
	read := func() *dbtypes.Slot {
		t.Helper()
		row := &dbtypes.Slot{}
		require.NoError(t, ReaderDb.GetContext(ctx, row, `SELECT * FROM slots WHERE slot = 84 AND root = $1`, root))
		return row
	}
	insert(&dbtypes.Slot{Slot: 84, Root: root, Status: dbtypes.Canonical, IlCount: 2, ProofCount: 1})
	require.Nil(t, read().EthBlockNumber)
	number := uint64(7)
	payload := &dbtypes.Slot{Slot: 84, Root: root, Status: dbtypes.Canonical,
		EthBlockNumber: &number, EthBlockHash: []byte{0x11}, EthBlockParentHash: []byte{0x10},
		EthTransactionCount: 3, EthBlockExtra: []byte{0xab}, EthBlockExtraText: "late payload",
		EthGasUsed: 21000, EthGasLimit: 30000000, EthBaseFee: 17, EthFeeRecipient: []byte{0xee},
		WithdrawCount: 2, WithdrawAmount: 32, BlobCount: 1,
		IlCount: dbtypes.MetadataUnknown, IlUnsatisfied: dbtypes.MetadataUnknown, ProofCount: dbtypes.MetadataUnknown}
	insert(payload)
	check := func() {
		t.Helper()
		row := read()
		require.Equal(t, payload.EthBlockNumber, row.EthBlockNumber)
		require.Equal(t, payload.EthBlockHash, row.EthBlockHash)
		require.Equal(t, payload.EthBlockParentHash, row.EthBlockParentHash)
		require.Equal(t, payload.EthTransactionCount, row.EthTransactionCount)
		require.Equal(t, payload.EthGasUsed, row.EthGasUsed)
		require.Equal(t, payload.EthGasLimit, row.EthGasLimit)
		require.Equal(t, payload.EthBaseFee, row.EthBaseFee)
		require.Equal(t, payload.EthFeeRecipient, row.EthFeeRecipient)
		require.Equal(t, payload.EthBlockExtra, row.EthBlockExtra)
		require.Equal(t, payload.EthBlockExtraText, row.EthBlockExtraText)
		require.Equal(t, payload.WithdrawCount, row.WithdrawCount)
		require.Equal(t, payload.WithdrawAmount, row.WithdrawAmount)
		require.Equal(t, payload.BlobCount, row.BlobCount)
		require.Equal(t, int16(2), row.IlCount)
		require.Equal(t, int16(1), row.ProofCount)
	}
	check()
	insert(&dbtypes.Slot{Slot: 84, Root: root, Status: dbtypes.Orphaned,
		IlCount: dbtypes.MetadataUnknown, IlUnsatisfied: dbtypes.MetadataUnknown, ProofCount: dbtypes.MetadataUnknown})
	check()
	require.Equal(t, dbtypes.Orphaned, read().Status)
}
