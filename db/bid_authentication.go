package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/jmoiron/sqlx"
)

const MaxBidObservationJSON = 512 * 1024
const BidAuthenticationPageSize = 16

func InsertBidAuthentication(item *dbtypes.BidAuthentication, tx *sqlx.Tx) error {
	if item == nil || item.Slot > math.MaxInt64 || len(item.Observer) == 0 || len(item.Observer) > 256 || len(item.SignedJSON) == 0 || len(item.SignedJSON) > MaxBidObservationJSON {
		return fmt.Errorf("invalid bid observation bounds")
	}
	if n := len(item.Signature); n != 96 && n != 2404 && n != 1556 {
		return fmt.Errorf("invalid bid authentication size")
	}
	var wire struct {
		Message *struct {
			Slot string `json:"slot"`
		} `json:"message"`
		Signature string `json:"signature"`
	}
	if err := json.Unmarshal(item.SignedJSON, &wire); err != nil || wire.Message == nil || !strings.HasPrefix(wire.Signature, "0x") {
		return fmt.Errorf("malformed signed bid observation")
	}
	slot, slotErr := strconv.ParseUint(wire.Message.Slot, 10, 64)
	signature, sigErr := hex.DecodeString(wire.Signature[2:])
	if slotErr != nil || sigErr != nil || slot != item.Slot || !bytes.Equal(signature, item.Signature) {
		return fmt.Errorf("signed bid evidence fields mismatch")
	}
	digest := sha256.Sum256(item.SignedJSON)
	if !bytes.Equal(item.WireID, digest[:]) {
		return fmt.Errorf("bid wire identity mismatch")
	}
	least := EngineQuery(map[dbtypes.DBEngineType]string{
		dbtypes.DBEnginePgsql:  "LEAST(bid_authentication.seen_offset, excluded.seen_offset)",
		dbtypes.DBEngineSqlite: "MIN(bid_authentication.seen_offset, excluded.seen_offset)",
	})
	_, err := tx.Exec(`INSERT INTO bid_authentication (wire_id,slot,observer,seen_offset,signature,signed_json) VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (wire_id,observer) DO UPDATE SET seen_offset = `+least, item.WireID, item.Slot, item.Observer, item.SeenOffset, item.Signature, item.SignedJSON)
	return err
}

// GetBidAuthentications pages exact public objects; errors remain explicit.
// One extra row reports truncation. Original rows survive highest-bid updates.
func GetBidAuthentications(ctx context.Context, slot uint64, offset uint64, includeJSON bool) ([]*dbtypes.BidAuthentication, bool, error) {
	if slot > math.MaxInt64 || offset > math.MaxInt64-BidAuthenticationPageSize {
		return nil, false, fmt.Errorf("bid observation offset/slot out of range")
	}
	columns := "wire_id,slot,observer,seen_offset,signature"
	if includeJSON {
		columns += ",signed_json"
	}
	items := []*dbtypes.BidAuthentication{}
	err := ReaderDb.SelectContext(ctx, &items, `SELECT `+columns+` FROM bid_authentication WHERE slot=$1 ORDER BY wire_id,observer LIMIT $2 OFFSET $3`, slot, BidAuthenticationPageSize+1, offset)
	if err != nil {
		return nil, false, err
	}
	more := len(items) > BidAuthenticationPageSize
	if more {
		items = items[:BidAuthenticationPageSize]
	}
	return items, more, nil
}
