package handlers

import (
	"math"
	"testing"

	"github.com/ethpandaops/dora/dbtypes"
)

func TestIndexedFeeMatchesActualPQReceiptRatherThanItsOfferedCap(t *testing.T) {
	// Frozen canonical block314: gasUsed0x7d371, effectiveGasPrice0x3.
	tx := &dbtypes.ElTransaction{TxType: 6, GasUsed: 512881, GasPrice: 0.000001403, EffGasPrice: 0.000000003}
	if fee := indexedTransactionFee(tx); math.Abs(fee-0.000000000001538643) > 1e-25 {
		t.Fatalf("receipt fee differs: %.20f", fee)
	}
	tx.EffGasPrice = 0
	if indexedTransactionFee(tx) != 0 {
		t.Fatal("zero effective price was replaced with the offered cap")
	}
	tx.TxType, tx.GasUsed, tx.GasPrice = 0, 21000, 2.5
	if math.Abs(indexedTransactionFee(tx)-0.0000525) > 1e-18 {
		t.Fatal("legacy gas-price receipt fallback changed")
	}
}
