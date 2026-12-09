package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// MaxSignedBidJSON bounds the complete public event before allocating a decoder.
// It accommodates the maximum4096 KZG commitments and both XMSS families.
const MaxSignedBidJSON = 512 * 1024

// SignedExecutionPayloadBid retains observed authentication without asserting
// independent cryptographic verification or inferring a fork from its length.
type SignedExecutionPayloadBid struct {
	Message    *gloas.ExecutionPayloadBid
	Signature  []byte
	SignedJSON []byte
}

func parseExecutionPayloadBidEvent(data []byte) (*SignedExecutionPayloadBid, error) {
	if len(data) > MaxSignedBidJSON {
		return nil, fmt.Errorf("signed bid event exceeds size bound")
	}
	var envelope struct {
		Version string          `json:"version"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}
	if len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		data = envelope.Data
	}
	var wire struct {
		Signature string `json:"signature"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, err
	}
	var message *gloas.ExecutionPayloadBid
	var signature []byte
	switch len(wire.Signature) {
	case 2 + 96*2:
		var bid gloas.SignedExecutionPayloadBid
		if err := json.Unmarshal(data, &bid); err != nil {
			return nil, err
		}
		message, signature = bid.Message, append([]byte(nil), bid.Signature[:]...)
	case 2 + pq.XMSSSignatureSize*2:
		if envelope.Version != "" && envelope.Version != "pq" {
			return nil, fmt.Errorf("XMSS bid requires PQ version")
		}
		var bid pq.SignedExecutionPayloadBid
		if err := json.Unmarshal(data, &bid); err != nil {
			return nil, err
		}
		message, signature = bid.Message, append([]byte(nil), bid.XMSSSignature[:]...)
	case 2 + pq.XMSSSignatureSizeV022*2:
		if envelope.Version != "" && envelope.Version != "pq" {
			return nil, fmt.Errorf("XMSS bid requires PQ version")
		}
		var bid pq.SignedExecutionPayloadBidV022
		if err := json.Unmarshal(data, &bid); err != nil {
			return nil, err
		}
		message, signature = bid.Message, append([]byte(nil), bid.NativeXMSSSignature[:]...)
	default:
		return nil, fmt.Errorf("unsupported bid signature size")
	}
	if message == nil {
		return nil, fmt.Errorf("signed bid message missing")
	}
	// Compact rather than project the signed object: retain auxiliary public fields.
	var retained bytes.Buffer
	if err := json.Compact(&retained, data); err != nil {
		return nil, err
	}
	return &SignedExecutionPayloadBid{Message: message, Signature: signature, SignedJSON: retained.Bytes()}, nil
}
