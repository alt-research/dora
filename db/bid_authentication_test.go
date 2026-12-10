package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/jmoiron/sqlx"
)

func bidObservation(size int, variant int, observer string, offset int32) *dbtypes.BidAuthentication {
	signature := bytes.Repeat([]byte{byte(variant + 1)}, size)
	raw := []byte(fmt.Sprintf(`{"message":{"slot":"42"},"variant":%d,"signature":"0x%s"}`, variant, hex.EncodeToString(signature)))
	digest := sha256.Sum256(raw)
	return &dbtypes.BidAuthentication{WireID: digest[:], Slot: 42, Observer: observer, SeenOffset: offset, Signature: signature, SignedJSON: raw}
}

func TestBidAuthenticationPersistsVariantsObserversAndEarliestTime(t *testing.T) {
	newTestDB(t)
	first := bidObservation(1556, 0, "cl-1", 100)
	insert := func(item *dbtypes.BidAuthentication) {
		t.Helper()
		if err := RunDBTransaction(func(tx *sqlx.Tx) error { return InsertBidAuthentication(item, tx) }); err != nil {
			t.Fatal(err)
		}
	}
	insert(first)
	later := *first
	later.SeenOffset = 200
	insert(&later)
	earlier := *first
	earlier.SeenOffset = -5
	insert(&earlier)
	other := *first
	other.Observer = "cl-2"
	insert(&other)
	insert(bidObservation(1556, 1, "cl-1", 17))
	insert(bidObservation(2404, 2, "cl-1", 18))
	insert(bidObservation(96, 3, "cl-1", 19))
	entries, more, err := GetBidAuthentications(context.Background(), 42, 0, true)
	if err != nil || more || len(entries) != 5 {
		t.Fatalf("durable observations=%d more=%v err=%v", len(entries), more, err)
	}
	found := false
	for _, entry := range entries {
		if bytes.Equal(entry.WireID, first.WireID) && entry.Observer == first.Observer {
			found = true
			if entry.SeenOffset != -5 || !bytes.Equal(entry.Signature, first.Signature) || !bytes.Equal(entry.SignedJSON, first.SignedJSON) {
				t.Fatal("evidence or earliest observation changed")
			}
		}
	}
	if !found {
		t.Fatal("original observation lost")
	}
	// A fresh SQL read does not depend on the in-memory highest-bid cache.
	preview, _, err := GetBidAuthentications(context.Background(), 42, 0, false)
	if err != nil || len(preview) != 5 || len(preview[0].SignedJSON) != 0 {
		t.Fatal("bounded public preview differs")
	}
}

func TestBidAuthenticationBoundedPaginationAndValidation(t *testing.T) {
	newTestDB(t)
	for i := 0; i < BidAuthenticationPageSize+2; i++ {
		item := bidObservation(1556, i, "cl-1", int32(i))
		if err := RunDBTransaction(func(tx *sqlx.Tx) error { return InsertBidAuthentication(item, tx) }); err != nil {
			t.Fatal(err)
		}
	}
	a, more, err := GetBidAuthentications(context.Background(), 42, 0, true)
	if err != nil || !more || len(a) != BidAuthenticationPageSize {
		t.Fatal("first page bound")
	}
	b, more, err := GetBidAuthentications(context.Background(), 42, BidAuthenticationPageSize, true)
	if err != nil || more || len(b) != 2 {
		t.Fatal("second page bound")
	}
	for _, x := range a {
		for _, y := range b {
			if bytes.Equal(x.WireID, y.WireID) {
				t.Fatal("duplicate across stable pages")
			}
		}
	}
	invalid := []*dbtypes.BidAuthentication{nil, bidObservation(97, 200, "cl-1", 0), bidObservation(1556, 201, "", 0)}
	mismatch := bidObservation(1556, 202, "cl-1", 0)
	mismatch.WireID[0] ^= 1
	invalid = append(invalid, mismatch)
	oversized := bidObservation(1556, 203, "cl-1", 0)
	oversized.SignedJSON = bytes.Repeat([]byte{'x'}, MaxBidObservationJSON+1)
	invalid = append(invalid, oversized)
	inconsistent := bidObservation(1556, 204, "cl-1", 0)
	inconsistent.Slot = 43
	invalid = append(invalid, inconsistent)
	wrongSignature := bidObservation(1556, 205, "cl-1", 0)
	wrongSignature.Signature[0] ^= 1
	invalid = append(invalid, wrongSignature)
	for _, item := range invalid {
		if err := RunDBTransaction(func(tx *sqlx.Tx) error { return InsertBidAuthentication(item, tx) }); err == nil {
			t.Fatal("invalid evidence accepted")
		}
	}
}
