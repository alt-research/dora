package pqc

import (
	"encoding/binary"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/ethpandaops/go-eth2-client/spec/all"
)

const (
	NativeProfile       = "eip8288-7188434f-pq780d3d1f-il-v1"
	NativeBaseProfile   = "eip8288-7188434f-pq780d3d1f-v1"
	NativeSDKRevision   = "9d84a9bf3f07f812c6ad7b7126787defa8db61f4"
	NativeProverProfile = "eip8288-7188434f-leanvm022-v1"
	NativeVerifyingKey  = "bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246"
)

func IsNativeProfile(profile string) bool {
	return profile == NativeProfile || profile == NativeBaseProfile
}
func IsSupportedProfile(profile string) bool {
	return profile == PublicProfile || profile == PrivateProfile || IsNativeProfile(profile)
}
func SDKForProfile(profile string) string {
	if profile == PublicProfile {
		return PublicVerifierRevision
	}
	if IsNativeProfile(profile) {
		return NativeSDKRevision
	}
	if profile == PrivateProfile {
		return SDKRevision
	}
	return ""
}

// BlockSignature selects a complete signature family. An empty genesis/self-build
// signature has no available signing leaf; a slot never supplies that value.
func BlockSignature(profile string, block *all.SignedBeaconBlock) ([]byte, *uint64) {
	if block == nil {
		return nil, nil
	}
	var wire []byte
	if IsNativeProfile(profile) {
		wire = block.NativeXMSSSignature[:]
	} else {
		wire = block.XMSSSignature[:]
	}
	var nonzero bool
	for _, b := range wire {
		nonzero = nonzero || b != 0
	}
	if !nonzero {
		return wire, nil
	}
	leaf := uint64(binary.LittleEndian.Uint32(wire[:4]))
	return wire, &leaf
}

func SummarizeSignature(wire []byte) *SignatureSummary {
	out := &SignatureSummary{Bytes: uint64(len(wire)), Hash: crypto.Keccak256Hash(wire).Hex(), Empty: true}
	switch len(wire) {
	case 96:
		out.Family = "BLS"
	case 2404:
		out.Family = "leanXMSS SDK0.19"
	case 1556:
		out.Family = "leanXMSS SDK0.22"
	default:
		out.Family = "Unknown"
	}
	for _, b := range wire {
		if b != 0 {
			out.Empty = false
			break
		}
	}
	if !out.Empty && (len(wire) == 1556 || len(wire) == 2404) {
		leaf := uint64(binary.LittleEndian.Uint32(wire[:4]))
		out.Leaf = &leaf
	}
	return out
}
