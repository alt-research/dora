package rpc

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func inclusionEventWire(t *testing.T, version string, signature []byte) []byte {
	t.Helper()
	wire, err := json.Marshal(map[string]any{"version": version, "data": map[string]any{
		"message":   map[string]any{"slot": "7", "validator_index": "2", "dependent_root": "0x" + strings.Repeat("11", 32), "transactions": []string{"0x0102"}},
		"signature": "0x" + hex.EncodeToString(signature),
	}})
	require.NoError(t, err)
	return wire
}

func TestInclusionListEventRetainsEverySignatureFamily(t *testing.T) {
	for _, item := range []struct {
		name, version string
		size          int
	}{{"bls", "heze", 96}, {"historical-pq-bls", "pq", 96}, {"sdk019", "pq", 2404}, {"sdk022", "pq", 1556}} {
		t.Run(item.name, func(t *testing.T) {
			signature := bytes.Repeat([]byte{0xa5}, item.size)
			binary.LittleEndian.PutUint32(signature, 323)
			event, err := parseInclusionListEvent(inclusionEventWire(t, item.version, signature))
			require.NoError(t, err)
			require.Equal(t, signature, event.Data.Signature)
			require.EqualValues(t, 7, event.Data.Message.Slot)
			require.EqualValues(t, 2, event.Data.Message.ValidatorIndex)
			require.Equal(t, []byte{1, 2}, []byte(event.Data.Message.Transactions[0]))
			// Patterned signatures test transport retention only, not validity.
			require.EqualValues(t, 323, binary.LittleEndian.Uint32(event.Data.Signature))
		})
	}
}

func TestInclusionListEventRejectsWrongVersionAndSignatureSizes(t *testing.T) {
	for _, size := range []int{0, 95, 97, 1555, 1557, 2403, 2405} {
		_, err := parseInclusionListEvent(inclusionEventWire(t, "pq", make([]byte, size)))
		require.Error(t, err)
	}
	for _, size := range []int{1556, 2404} {
		_, err := parseInclusionListEvent(inclusionEventWire(t, "heze", make([]byte, size)))
		require.Error(t, err)
	}
	_, err := parseInclusionListEvent([]byte(`{"version":"pq","data":null}`))
	require.Error(t, err)
}
