package dbtypes

// BidAuthentication is exact public SSE evidence. Its key retains distinct
// signed objects and each observer independently of the legacy bid cache key.
type BidAuthentication struct {
	WireID     []byte `db:"wire_id"`
	Slot       uint64 `db:"slot"`
	Observer   string `db:"observer"`
	SeenOffset int32  `db:"seen_offset"`
	Signature  []byte `db:"signature"`
	SignedJSON []byte `db:"signed_json"`
}
