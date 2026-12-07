package utils

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

func TestValidatorKeyRoundTripPreservesConsensusIdentityAndLegacyAlias(t *testing.T) {
	xmss := pq.XMSSPubKey{0xc7, 0x2f, 0x95, 0x16, 0x5f}
	key := xmss.DepositPubKey()
	for _, prefix := range []string{"", "0x", "0X"} {
		parsed, err := ParseValidatorPublicKey(prefix+hex.EncodeToString(xmss[:]), true)
		if err != nil || parsed != key {
			t.Fatalf("PQ cache identity: %x %v", parsed, err)
		}
	}
	if !bytes.Equal(ValidatorPublicKeyBytes(key, true), xmss[:]) {
		t.Fatal("public XMSS key was padded")
	}
	legacy := phase0.BLSPubKey{0x97, 0x25}
	parsed, err := ParseValidatorPublicKey(legacy.String(), false)
	if err != nil || parsed != legacy || !bytes.Equal(ValidatorPublicKeyBytes(legacy, false), legacy[:]) {
		t.Fatal("legacy BLS identity changed")
	}
	alias, err := ParseValidatorPublicKey(key.String(), true)
	if err != nil || alias != key {
		t.Fatal("retained PQ deposit alias stopped resolving")
	}
}

func TestValidatorKeyLengthsNeverPanicOrAliasAnIndex(t *testing.T) {
	for _, length := range []int{0, 1, 16, 31, 33, 47, 49, 96} {
		if _, err := ParseValidatorPublicKey("0x"+strings.Repeat("11", length), true); err == nil {
			t.Fatalf("accepted malformed length %d", length)
		}
	}
	for _, value := range []string{"0xnot-hex", "0x1", "0x" + strings.Repeat("11", 32)} {
		if _, err := ParseValidatorPublicKey(value, false); err == nil {
			t.Fatalf("BLS lookup accepted %q", value)
		}
	}
}

func TestValidatorKeyPrefixTargetsTheUnchangedInternalIndex(t *testing.T) {
	prefix := []byte{0xc7, 0x2f}
	translated := ValidatorPublicKeyFilter(prefix, true)
	if len(translated) != pq.DepositPrefixSize+2 || !bytes.Equal(translated[pq.DepositPrefixSize:], prefix) {
		t.Fatal("PQ prefix does not match the existing index")
	}
	if !bytes.Equal(ValidatorPublicKeyFilter(prefix, false), prefix) || len(ValidatorPublicKeyFilter(nil, true)) != 0 {
		t.Fatal("BLS or empty prefix changed")
	}
	alias := make([]byte, 48)
	if len(ValidatorPublicKeyFilter(alias, true)) != 48 {
		t.Fatal("full retained alias changed")
	}
}
