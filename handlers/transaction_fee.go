package handlers

import "github.com/ethpandaops/dora/dbtypes"

// Index prices are Gwei. The transaction's offered cap is not the receipt's
// effective price. Only legacy gas-price transactions permit that fallback.
func indexedTransactionFee(tx *dbtypes.ElTransaction) float64 {
	price := tx.EffGasPrice
	if price == 0 && tx.TxType&dbtypes.ElTxTypeMask <= 1 {
		price = tx.GasPrice
	}
	return float64(tx.GasUsed) * price / 1e9
}
