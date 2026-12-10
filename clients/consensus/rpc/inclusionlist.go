package rpc

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	v1 "github.com/ethpandaops/go-eth2-client/api/v1"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// SignedInclusionList preserves the complete observed authentication. Decoding
// identifies a wire family; it does not independently verify the signature.
type SignedInclusionList struct {
	Message   *v1.InclusionList
	Signature []byte
}

// SameContent compares the exact unsigned statement. Different authentication
// over one statement is distinct wire evidence, but is not equivocation.
func (list *SignedInclusionList) SameContent(other *SignedInclusionList) bool {
	if list == nil || other == nil || list.Message == nil || other.Message == nil {
		return false
	}
	a, b := list.Message, other.Message
	if a.Slot != b.Slot || a.ValidatorIndex != b.ValidatorIndex || a.DependentRoot != b.DependentRoot || len(a.Transactions) != len(b.Transactions) {
		return false
	}
	for i, tx := range a.Transactions {
		if !bytes.Equal(tx, b.Transactions[i]) {
			return false
		}
	}
	return true
}

type InclusionListEvent struct {
	Version spec.DataVersion
	Data    *SignedInclusionList
}

func InclusionListFromLegacy(list *v1.SignedInclusionList) *SignedInclusionList {
	if list == nil {
		return nil
	}
	return &SignedInclusionList{Message: list.Message, Signature: append([]byte(nil), list.Signature[:]...)}
}

func ValidInclusionListSignatureSize(size int) bool {
	return size == 96 || size == pq.XMSSSignatureSize || size == pq.XMSSSignatureSizeV022
}

func parseInclusionListEvent(data []byte) (*InclusionListEvent, error) {
	var wire struct {
		Version spec.DataVersion `json:"version"`
		Data    *struct {
			Message   json.RawMessage `json:"message"`
			Signature string          `json:"signature"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, err
	}
	if wire.Data == nil || len(wire.Data.Message) == 0 {
		return nil, fmt.Errorf("inclusion list message missing")
	}
	encoded := strings.TrimPrefix(wire.Data.Signature, "0x")
	if len(encoded) > 2*pq.XMSSSignatureSize {
		return nil, fmt.Errorf("inclusion list signature exceeds supported wire size")
	}
	signature, err := hex.DecodeString(encoded)
	if err != nil || !ValidInclusionListSignatureSize(len(signature)) {
		return nil, fmt.Errorf("unsupported inclusion list signature size/encoding")
	}
	if len(signature) == 96 {
		// Keep the original decoder, including its version/message checks, for
		// every historically supported BLS event.
		var legacy v1.InclusionListEvent
		if err := json.Unmarshal(data, &legacy); err != nil {
			return nil, err
		}
		return &InclusionListEvent{Version: legacy.Version, Data: InclusionListFromLegacy(legacy.Data)}, nil
	}
	if wire.Version != spec.DataVersionPQ {
		return nil, fmt.Errorf("XMSS inclusion list requires the PQ event version")
	}
	var message v1.InclusionList
	if err := json.Unmarshal(wire.Data.Message, &message); err != nil {
		return nil, err
	}
	return &InclusionListEvent{Version: wire.Version, Data: &SignedInclusionList{Message: &message, Signature: signature}}, nil
}
