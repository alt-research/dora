package beacon

import (
	"bytes"
	"encoding/binary"
	"testing"

	btypes "github.com/ethpandaops/dora/blockdb/types"
	"github.com/ethpandaops/dora/clients/consensus/rpc"
	"github.com/stretchr/testify/require"
)

func TestNativeInclusionAuthenticationRetainsCacheAndCrashCopies(t *testing.T) {
	indexer := newTestMetadataIndexer(t, true)
	cache := indexer.inclusionListCache
	legacy := testInclusionList(100, 11, 1, []byte{1, 2})
	for _, size := range []int{1556, 2404} {
		signature := bytes.Repeat([]byte{0x72}, size)
		binary.LittleEndian.PutUint32(signature, 323)
		list := &rpc.SignedInclusionList{Message: legacy.Message, Signature: signature}
		cache.addInclusionListRecord(list, "cl-a", 2000)
		cache.addInclusionListRecord(list, "cl-b", 1500)
		cached := cache.lists[100][len(cache.lists[100])-1]
		encoded, err := cache.encodeInclusionListItem(cached)
		require.NoError(t, err)
		restored, seen, err := cache.decodeInclusionListItem(encoded)
		require.NoError(t, err)
		require.Equal(t, list.Signature, restored.Signature)
		require.Equal(t, list.Message, restored.Message)
		require.Equal(t, map[string]int32{"cl-a": 2000, "cl-b": 1500}, seen)
		require.Error(t, func() error { _, _, err := cache.decodeInclusionListItem(encoded[:len(encoded)-1]); return err }())
		other := append([]byte(nil), signature...)
		other[len(other)-1] ^= 1
		cache.addInclusionListRecord(&rpc.SignedInclusionList{Message: list.Message, Signature: other}, "cl-a", 2200)
	}
	require.Len(t, cache.lists[100], 4)
	object := cache.getSlotObject(100)
	raw, err := btypes.EncodeSlotMeta(object)
	require.NoError(t, err)
	restored, err := btypes.DecodeSlotMeta(raw)
	require.NoError(t, err)
	require.Len(t, restored.InclusionLists.Lists, 4)
	for i, list := range cache.lists[100] {
		require.Equal(t, list.list.Signature, restored.InclusionLists.Lists[i].SignatureBytes())
	}
}

func TestHistoricalInclusionCrashSSZRemainsIdentical(t *testing.T) {
	indexer := newTestMetadataIndexer(t, true)
	legacy := testInclusionList(100, 11, 1, []byte{1, 2})
	want, err := indexer.dynSsz.MarshalSSZ(legacy)
	require.NoError(t, err)
	record := &cachedInclusionList{list: rpc.InclusionListFromLegacy(legacy), seen: map[string]int32{}}
	encoded, err := indexer.inclusionListCache.encodeInclusionListItem(record)
	require.NoError(t, err)
	size := int(binary.BigEndian.Uint32(encoded[:4]))
	require.Equal(t, want, encoded[4:4+size])
	restored, _, err := indexer.inclusionListCache.decodeInclusionListItem(encoded)
	require.NoError(t, err)
	require.Equal(t, legacy.Message, restored.Message)
	require.Equal(t, legacy.Signature[:], restored.Signature)
}
