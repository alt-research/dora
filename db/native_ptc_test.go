package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/jmoiron/sqlx"
)

func nativePTCRecord(leaf byte, observer string, offset int32) *dbtypes.NativePTCObservation {
	signature := make([]byte, 1556)
	signature[0] = leaf
	signature[1555] = 1
	root := bytes.Repeat([]byte{0x12}, 32)
	raw := []byte(fmt.Sprintf(`{"validator_index":"9","data":{"beacon_block_root":"0x%x","slot":"42","payload_present":true,"blob_data_available":false},"signature":"0x%s"}`, root, hex.EncodeToString(signature)))
	digest := sha256.Sum256(raw)
	return &dbtypes.NativePTCObservation{WireID: digest[:], BlockRoot: root, Slot: 42, ValidatorIndex: 9, Observer: observer, SeenOffset: offset, SignedJSON: raw}
}

func TestNativePTCObservationsSurviveSQLReopenWithVariantsAndObservers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "native-ptc.sqlite")
	reader, writer, engine := ReaderDb, writerDb, DbEngine
	DbEngine = dbtypes.DBEngineSqlite
	t.Cleanup(func() { ReaderDb, writerDb, DbEngine = reader, writer, engine })
	open := func() *sqlx.DB {
		t.Helper()
		conn, err := sqlx.Connect("sqlite3", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		ReaderDb, writerDb = conn, conn
		return conn
	}
	conn := open()
	if err := ApplyEmbeddedDbSchema(-2); err != nil {
		t.Fatal(err)
	}
	first := nativePTCRecord(0, "cl-1", 200)
	for _, row := range []*dbtypes.NativePTCObservation{first, nativePTCRecord(0, "cl-1", 100), nativePTCRecord(0, "cl-2", 150), nativePTCRecord(1, "cl-1", 220)} {
		if err := RunDBTransaction(func(tx *sqlx.Tx) error { return InsertNativePTCObservation(row, tx) }); err != nil {
			t.Fatal(err)
		}
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	open()
	rows, more, err := GetNativePTCObservations(context.Background(), first.BlockRoot, 42, 0)
	if err != nil || more || len(rows) != 3 {
		t.Fatalf("retained rows=%d more=%v err=%v", len(rows), more, err)
	}
	found := false
	for _, row := range rows {
		if bytes.Equal(row.WireID, first.WireID) && row.Observer == "cl-1" {
			found = true
			if row.SeenOffset != 100 || !bytes.Equal(row.SignedJSON, first.SignedJSON) {
				t.Fatal("original authentication or earliest time lost")
			}
		}
	}
	if !found {
		t.Fatal("original zero-leaf observation missing")
	}
	other, _, err := GetNativePTCObservations(context.Background(), bytes.Repeat([]byte{0x13}, 32), 42, 0)
	if err != nil || len(other) != 0 {
		t.Fatal("observations crossed fork root")
	}
}

func TestNativePTCObservationBoundsPaginationAndSignedIdentity(t *testing.T) {
	newTestDB(t)
	for i := 0; i < NativePTCPageSize+1; i++ {
		row := nativePTCRecord(byte(i), "cl-1", int32(i))
		if err := RunDBTransaction(func(tx *sqlx.Tx) error { return InsertNativePTCObservation(row, tx) }); err != nil {
			t.Fatal(err)
		}
	}
	first := nativePTCRecord(0, "cl-1", 0)
	a, more, err := GetNativePTCObservations(t.Context(), first.BlockRoot, 42, 0)
	if err != nil || !more || len(a) != NativePTCPageSize {
		t.Fatal("first page bounds differ")
	}
	b, more, err := GetNativePTCObservations(t.Context(), first.BlockRoot, 42, NativePTCPageSize)
	if err != nil || more || len(b) != 1 {
		t.Fatal("second page bounds differ")
	}
	for _, row := range a {
		if bytes.Equal(row.WireID, b[0].WireID) {
			t.Fatal("pagination repeated signed evidence")
		}
	}
	for _, mutate := range []func(*dbtypes.NativePTCObservation){func(x *dbtypes.NativePTCObservation) { x.Slot++ }, func(x *dbtypes.NativePTCObservation) { x.ValidatorIndex++ }, func(x *dbtypes.NativePTCObservation) { x.BlockRoot[0] ^= 1 }, func(x *dbtypes.NativePTCObservation) { x.WireID[0] ^= 1 }, func(x *dbtypes.NativePTCObservation) { x.Observer = "" }, func(x *dbtypes.NativePTCObservation) {
		x.SignedJSON = bytes.Repeat([]byte("x"), MaxNativePTCObservationJSON+1)
	}} {
		row := nativePTCRecord(201, "cl-1", 0)
		mutate(row)
		if err := RunDBTransaction(func(tx *sqlx.Tx) error { return InsertNativePTCObservation(row, tx) }); err == nil {
			t.Fatal("inconsistent native PTC evidence accepted")
		}
	}
}
