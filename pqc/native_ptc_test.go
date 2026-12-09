package pqc

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

func ptcViewRecord(root phase0.Root, leaf byte, present bool, observer string) *dbtypes.NativePTCObservation {
	sig := make([]byte, 1556)
	sig[0] = leaf
	sig[1555] = 1
	raw := []byte(fmt.Sprintf(`{"validator_index":"9","data":{"beacon_block_root":"0x%x","slot":"42","payload_present":%t,"blob_data_available":false},"signature":"0x%x"}`, root[:], present, sig))
	digest := sha256.Sum256(raw)
	return &dbtypes.NativePTCObservation{WireID: digest[:], BlockRoot: root[:], Slot: 42, ValidatorIndex: 9, Observer: observer, SeenOffset: 45000, SignedJSON: raw}
}

func TestNativePTCViewCountsCommitteePositionsWithoutInventingAggregates(t *testing.T) {
	root := phase0.Root{0x12}
	committee := []phase0.ValidatorIndex{2, 9, 9, 3, 4, 9, 5, 6}
	rows := []*dbtypes.NativePTCObservation{ptcViewRecord(root, 0, true, "cl-1"), ptcViewRecord(root, 0, true, "cl-2"), ptcViewRecord(root, 1, true, "cl-1")}
	view, err := BuildNativePTCView(42, root, 8, committee, rows, false, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if view.Slot != 42 || view.Status != "observed" || view.ObservedValidators != 1 || view.ObservedPositions == nil || *view.ObservedPositions != 3 || len(view.ConflictingValidators) != 0 {
		t.Fatalf("incorrect observed seat view: %+v", view)
	}
	first := view.Observations[0]
	if first.Authentication.Empty || first.Authentication.Leaf == nil || *first.Authentication.Leaf != 0 || first.Authentication.Bytes != 1556 || len(first.Positions) != 3 || first.Positions[2] != 5 || !bytes.Equal(first.SignedJSON, rows[0].SignedJSON) {
		t.Fatal("zero leaf, retained bytes or repeated committee positions lost")
	}
	rows = append(rows, ptcViewRecord(root, 2, false, "cl-1"))
	view, err = BuildNativePTCView(42, root, 8, committee, rows, false, 0, false)
	if err != nil || len(view.ConflictingValidators) != 1 || view.ConflictingValidators[0] != 9 || len(view.Observations[0].SignedJSON) != 0 {
		t.Fatal("conflicting flags or bounded preview differ")
	}
}

func TestNativePTCViewKeepsUnknownAndIncompleteObservationSeparate(t *testing.T) {
	root := phase0.Root{0x12}
	view, err := BuildNativePTCView(42, root, 8, nil, nil, false, 0, false)
	if err != nil || view.Status != "unavailable" || view.CommitteeAvailable || view.ObservedPositions != nil {
		t.Fatal("missing committee/observations misreported")
	}
	raw, _ := json.Marshal(view)
	for _, key := range []string{`"non_voter`, `"participation"`, `"aggregates"`, `"voted_slot"`} {
		if strings.Contains(string(raw), key) {
			t.Fatal("legacy participation claim in native view")
		}
	}
	view, err = BuildNativePTCView(42, root, 8, nil, []*dbtypes.NativePTCObservation{ptcViewRecord(root, 1, true, "cl-1")}, true, 64, true)
	if err != nil || view.Status != "partial" || view.NextOffset != 65 || view.Observations[0].Membership != "unavailable" || view.ObservedPositions != nil {
		t.Fatal("partial page or unknown committee misreported")
	}
}

func TestNativePTCViewRejectsCrossRootAndCorruptSignedEvidence(t *testing.T) {
	root := phase0.Root{0x12}
	for _, change := range []func(*dbtypes.NativePTCObservation){func(row *dbtypes.NativePTCObservation) { row.Slot++ }, func(row *dbtypes.NativePTCObservation) { row.WireID[0] ^= 1 }, func(row *dbtypes.NativePTCObservation) { row.ValidatorIndex++ }, func(row *dbtypes.NativePTCObservation) { row.BlockRoot = []byte{1} }, func(row *dbtypes.NativePTCObservation) { row.SignedJSON = []byte(`{}`) }} {
		row := ptcViewRecord(root, 0, true, "cl-1")
		change(row)
		if _, err := BuildNativePTCView(42, root, 8, nil, []*dbtypes.NativePTCObservation{row}, false, 0, true); err == nil {
			t.Fatal("mismatched PTC evidence displayed")
		}
	}
}
