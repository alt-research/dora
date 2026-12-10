package types

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/require"
)

func nativeListObject(t *testing.T) *SlotMeta {
	t.Helper()
	lists := make([]*SlotInclusionList, 0, 3)
	for i, size := range []int{96, 2404, 1556} {
		list := buildTestInclusionList(uint64(i+1), []uint16{0}, map[int]int32{0: 100, 1: 200}, 2)
		signature := bytes.Repeat([]byte{byte(i + 1)}, size)
		binary.LittleEndian.PutUint32(signature, 323)
		list.SetSignatureBytes(signature)
		lists = append(lists, list)
	}
	return &SlotMeta{Slot: 100, Clients: []string{"cl-a", "cl-b"}, Bids: []*SlotMetaBid{}, InclusionLists: &SlotInclusionLists{
		Committees: []*SlotInclusionListCommittee{}, Transactions: [][]byte{{1, 2}}, TxHashes: [][32]byte{{1}}, Lists: lists,
		Evals: []*SlotInclusionListEval{{BlockRoot: [32]byte{2}, ListFlags: []byte{1, 2, 4}, Txs: []SlotInclusionListTx{{Status: ILTxStatusIncluded}}}},
	}}
}

func TestNativeInclusionListsRoundtripAndRangedRead(t *testing.T) {
	object := nativeListObject(t)
	raw, err := EncodeSlotMeta(object)
	require.NoError(t, err)
	decoded, err := DecodeSlotMeta(raw)
	require.NoError(t, err)
	require.Equal(t, object, decoded)
	partial, err := DecodeSlotMetaSections(raw, SlotMetaFlagInclusionLists)
	require.NoError(t, err)
	require.Len(t, partial.InclusionLists.Lists, 3)
	for i, list := range object.InclusionLists.Lists {
		require.Equal(t, list.SignatureBytes(), partial.InclusionLists.Lists[i].SignatureBytes())
		require.Equal(t, list.Key(), partial.InclusionLists.Lists[i].Key())
	}
	merged := MergeSlotMeta(object, decoded)
	require.Len(t, merged.InclusionLists.Lists, 3)
	for i, list := range object.InclusionLists.Lists {
		require.Equal(t, list.SignatureBytes(), merged.InclusionLists.Lists[i].SignatureBytes())
	}
	// Native auth is owned by the merged object, just like historical arrays.
	want := append([]byte(nil), merged.InclusionLists.Lists[2].SignatureBytes()...)
	object.InclusionLists.Lists[2].NativeSignature[0] ^= 1
	require.Equal(t, want, merged.InclusionLists.Lists[2].SignatureBytes())
}

func TestNativeInclusionListsRejectMalformedAndAmbiguousAuthentication(t *testing.T) {
	object := nativeListObject(t)
	sections, _, err := encodeInclusionListSections(object.InclusionLists, 2)
	require.NoError(t, err)
	var raw []byte
	for _, section := range sections {
		if section.Type == MetaSectionNativeInclusionLists {
			raw = section.Data
		}
	}
	require.NotEmpty(t, raw)
	for _, offset := range []int{46, 47, 48} {
		bad := append([]byte(nil), raw...)
		bad[offset] ^= 0xff
		_, err := decodeInclusionListRecords(bad, 1, true)
		require.Error(t, err)
	}
	_, err = decodeInclusionListRecords(raw[:len(raw)-1], 1, true)
	require.Error(t, err)
	_, err = decodeInclusionListSections(append(sections, &SlotMetaSection{Type: MetaSectionInclusionLists, Data: []byte{0, 0}}), 1)
	require.Error(t, err)
	object.InclusionLists.Lists[2].Signature[0] = 1
	_, err = EncodeSlotMeta(object)
	require.Error(t, err)
	object.InclusionLists.Lists[2].SetSignatureBytes(make([]byte, 1555))
	_, err = EncodeSlotMeta(object)
	require.Error(t, err)
}
