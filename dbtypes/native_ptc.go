package dbtypes

type NativePTCObservation struct {
	WireID         []byte `db:"wire_id"`
	BlockRoot      []byte `db:"block_root"`
	Slot           uint64 `db:"slot"`
	ValidatorIndex uint64 `db:"validator_index"`
	Observer       string `db:"observer"`
	SeenOffset     int32  `db:"seen_offset"`
	SignedJSON     []byte `db:"signed_json"`
}
