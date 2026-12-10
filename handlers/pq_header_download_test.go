package handlers

import (
	"testing"

	"github.com/ethpandaops/dora/services"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/stretchr/testify/require"
)

func TestHeaderDownloadsRetainFullPQSignatureAndLegacyWire(t *testing.T) {
	b := &services.CombinedBlockResponse{
		Header: &phase0.SignedBeaconBlockHeader{Message: &phase0.BeaconBlockHeader{Slot: 363, ProposerIndex: 98}, Signature: phase0.BLSSignature{0x77}},
		Block:  &all.SignedBeaconBlock{Version: spec.DataVersionPQ},
	}
	b.Block.XMSSSignature[0] = 0x58
	b.Block.XMSSSignature[2403] = 0x91
	raw, err := marshalDownloadedHeader(b, false)
	require.NoError(t, err)
	var jsonHeader pq.SignedBeaconBlockHeader
	require.NoError(t, jsonHeader.UnmarshalJSON(raw))
	require.Equal(t, b.Block.XMSSSignature, jsonHeader.XMSSSignature)
	require.Equal(t, b.Header.Message, jsonHeader.Message)
	raw, err = marshalDownloadedHeader(b, true)
	require.NoError(t, err)
	require.Len(t, raw, 112+pq.XMSSSignatureSize)
	var sszHeader pq.SignedBeaconBlockHeader
	require.NoError(t, sszHeader.UnmarshalSSZ(raw))
	require.Equal(t, b.Block.XMSSSignature, sszHeader.XMSSSignature)
	require.Equal(t, b.Header.Message, sszHeader.Message)
	b.Block.Version = spec.DataVersionDeneb
	for _, ssz := range []bool{false, true} {
		got, err := marshalDownloadedHeader(b, ssz)
		require.NoError(t, err)
		var want []byte
		if ssz {
			want, err = b.Header.MarshalSSZ()
		} else {
			want, err = b.Header.MarshalJSON()
		}
		require.NoError(t, err)
		require.Equal(t, want, got, "legacy header encoding changed")
	}
}

func TestNativeHeaderDownloadsPreserveEntire1556ByteSignature(t *testing.T) {
	b := &services.CombinedBlockResponse{Header: &phase0.SignedBeaconBlockHeader{Message: &phase0.BeaconBlockHeader{Slot: 363, ProposerIndex: 98}}, Block: &all.SignedBeaconBlock{Version: spec.DataVersionPQ}}
	b.Block.NativeXMSSSignature[0] = 0x34
	b.Block.NativeXMSSSignature[1] = 0x12
	b.Block.NativeXMSSSignature[1555] = 0x99
	for _, ssz := range []bool{false, true} {
		raw, err := marshalDownloadedHeader(b, ssz, "eip8288-7188434f-pq780d3d1f-il-v1")
		require.NoError(t, err)
		var view pq.SignedBeaconBlockHeaderV022
		if ssz {
			require.Len(t, raw, 112+1556)
			require.NoError(t, view.UnmarshalSSZ(raw))
		} else {
			require.NoError(t, view.UnmarshalJSON(raw))
		}
		require.Equal(t, b.Block.NativeXMSSSignature, view.NativeXMSSSignature)
		require.Equal(t, b.Header.Message, view.Message)
	}
}
