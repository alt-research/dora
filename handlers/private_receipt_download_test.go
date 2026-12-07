package handlers

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	bdbtypes "github.com/ethpandaops/dora/blockdb/types"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/golang/snappy"
	"github.com/stretchr/testify/require"
)

func TestPrivateReceiptDownloadUsesSharedIDsInRetainedDXTX(t *testing.T) {
	var f struct {
		Profile string `json:"profile"`
		Header  struct {
			Hash         common.Hash   `json:"hash"`
			Transactions []common.Hash `json:"transactions"`
		} `json:"header"`
		Transactions []string `json:"transactions"`
	}
	raw, err := os.ReadFile("../pqc/testdata/private-aggregate.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &f))
	sections := make([]bdbtypes.ExecDataTxSectionData, len(f.Transactions))
	wire := make([]bellatrix.Transaction, len(f.Transactions))
	for i, v := range f.Transactions {
		decoded, e := hexutil.Decode(v)
		require.NoError(t, e)
		wire[i] = decoded
		meta := &bdbtypes.ReceiptMetaData{Status: 1, TxType: 6, GasUsed: uint64(i + 1), CumulativeGasUsed: uint64((i + 1) * (i + 2) / 2)}
		encoded, e := bdbtypes.EncodeReceiptMetaSection(meta, &bdbtypes.FrameReceiptData{})
		require.NoError(t, e)
		sections[i] = bdbtypes.ExecDataTxSectionData{TxHash: [32]byte(f.Header.Transactions[i]), ReceiptMetaData: snappy.Encode(nil, encoded), ReceiptMetaUncompLen: uint32(len(encoded))}
	}
	blob := bdbtypes.BuildExecDataObject(1, 1, nil, 0, sections)
	_, err = buildReceiptsFromFullBlob(blob, wire, f.Header.Hash.Hex(), "0x1")
	require.Error(t, err, "public Frame decoder must not silently reinterpret private six-field wire")
	receipts, err := buildReceiptsFromFullBlob(blob, wire, f.Header.Hash.Hex(), "0x1", pqc.PrivateProfile)
	require.NoError(t, err)
	require.Len(t, receipts, len(wire))
	for i, r := range receipts {
		require.Equal(t, f.Header.Transactions[i].Hex(), r.TransactionHash)
		require.Equal(t, hexutil.EncodeUint64(uint64(i+1)), r.GasUsed)
	}
	wrong := append([]bellatrix.Transaction{}, wire...)
	wrong[0] = append(bellatrix.Transaction{}, wrong[0]...)
	wrong[0][len(wrong[0])-1] ^= 1
	_, err = buildReceiptsFromFullBlob(blob, wrong, f.Header.Hash.Hex(), "0x1", pqc.PrivateProfile)
	require.Error(t, err, "changed wire must not select a retained receipt by a guessed ID")
}
