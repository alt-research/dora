package utils

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// ValidatorPublicKeyBytes exposes the consensus key, not the internal deposit
// cache's 48-byte representation. Legacy BLS callers keep their original key.
func ValidatorPublicKeyBytes(key phase0.BLSPubKey, pqEnabled bool) []byte {
	if pqEnabled {
		return key[pq.DepositPrefixSize:]
	}
	return key[:]
}

// ParseValidatorPublicKey converts an external consensus key to the existing
// cache identity. The 48-byte alias stays accepted for retained links; short or
// malformed input must never reach an unchecked slice-to-array conversion.
func ParseValidatorPublicKey(value string, pqEnabled bool) (phase0.BLSPubKey, error) {
	var key phase0.BLSPubKey
	value = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(value), "0x"), "0X")
	raw, err := hex.DecodeString(value)
	if err != nil {
		return key, fmt.Errorf("invalid validator public key: %w", err)
	}
	switch {
	case len(raw) == len(key):
		copy(key[:], raw)
	case pqEnabled && len(raw) == pq.XMSSPubKeySize:
		copy(key[pq.DepositPrefixSize:], raw)
	default:
		return key, fmt.Errorf("invalid validator public key length %d", len(raw))
	}
	return key, nil
}

// ValidatorPublicKeyFilter translates a PQ public-key prefix to the unchanged
// deposit-key index. Full 48-byte aliases continue to work on retained data.
func ValidatorPublicKeyFilter(prefix []byte, pqEnabled bool) []byte {
	if pqEnabled && len(prefix) > 0 && len(prefix) <= pq.XMSSPubKeySize {
		return append(make([]byte, pq.DepositPrefixSize), prefix...)
	}
	return prefix
}
