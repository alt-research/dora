package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"

	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/jmoiron/sqlx"
)

const NativePTCPageSize = 64
const MaxNativePTCObservationJSON = 8192

func InsertNativePTCObservation(item *dbtypes.NativePTCObservation, tx *sqlx.Tx) error {
	if item == nil || item.Slot > math.MaxInt64 || item.ValidatorIndex > math.MaxInt64 || len(item.BlockRoot) != 32 || len(item.Observer) == 0 || len(item.Observer) > 256 || len(item.SignedJSON) == 0 || len(item.SignedJSON) > MaxNativePTCObservationJSON {
		return fmt.Errorf("native PTC observation bounds differ")
	}
	var message pq.PayloadAttestationMessageV022
	if err := json.Unmarshal(item.SignedJSON, &message); err != nil || message.Data == nil {
		return fmt.Errorf("native PTC signed object malformed")
	}
	if uint64(message.Data.Slot) != item.Slot || uint64(message.ValidatorIndex) != item.ValidatorIndex || !bytes.Equal(message.Data.BeaconBlockRoot[:], item.BlockRoot) {
		return fmt.Errorf("native PTC signed fields differ")
	}
	digest := sha256.Sum256(item.SignedJSON)
	if !bytes.Equal(digest[:], item.WireID) {
		return fmt.Errorf("native PTC wire identity differs")
	}
	least := EngineQuery(map[dbtypes.DBEngineType]string{
		dbtypes.DBEnginePgsql:  "LEAST(native_ptc_observations.seen_offset, excluded.seen_offset)",
		dbtypes.DBEngineSqlite: "MIN(native_ptc_observations.seen_offset, excluded.seen_offset)",
	})
	_, err := tx.Exec(`INSERT INTO native_ptc_observations (wire_id,block_root,slot,validator_index,observer,seen_offset,signed_json) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (wire_id,observer) DO UPDATE SET seen_offset = `+least, item.WireID, item.BlockRoot, item.Slot, item.ValidatorIndex, item.Observer, item.SeenOffset, item.SignedJSON)
	return err
}

func GetNativePTCObservations(ctx context.Context, root []byte, slot, offset uint64) ([]*dbtypes.NativePTCObservation, bool, error) {
	if len(root) != 32 || slot > math.MaxInt64 || offset > math.MaxInt64-NativePTCPageSize {
		return nil, false, fmt.Errorf("native PTC lookup bounds differ")
	}
	items := []*dbtypes.NativePTCObservation{}
	err := ReaderDb.SelectContext(ctx, &items, `SELECT wire_id,block_root,slot,validator_index,observer,seen_offset,signed_json FROM native_ptc_observations WHERE block_root=$1 AND slot=$2 ORDER BY wire_id,observer LIMIT $3 OFFSET $4`, root, slot, NativePTCPageSize+1, offset)
	if err != nil {
		return nil, false, err
	}
	more := len(items) > NativePTCPageSize
	if more {
		items = items[:NativePTCPageSize]
	}
	return items, more, nil
}
