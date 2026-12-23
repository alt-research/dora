// Package rc3 adapts the public-01 Lighthouse Gloas envelope. Only the EL
// payload gains field 19. Requests and the 96-byte signature stay Gloas.
package rc3

import (
	"encoding/json"
	"errors"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	dynssz "github.com/pk910/dynamic-ssz"
)

const Profile = "eth2030-8288-p0-v6"

type envelope struct {
	Message   *message            `json:"message"`
	Signature phase0.BLSSignature `json:"signature" ssz-size:"96"`
}
type message struct {
	Payload               *pq.ExecutionPayloadCurrent `json:"payload" ssz-index:"0"`
	ExecutionRequests     *gloas.ExecutionRequests    `json:"execution_requests" ssz-index:"1"`
	BuilderIndex          gloas.BuilderIndex          `json:"builder_index" ssz-index:"2"`
	BeaconBlockRoot       phase0.Root                 `json:"beacon_block_root" ssz-index:"3"`
	ParentBeaconBlockRoot phase0.Root                 `json:"parent_beacon_block_root" ssz-index:"4"`
}

func Extended(s *all.SignedExecutionPayloadEnvelope) bool {
	return s != nil && s.Version == spec.DataVersionGloas && s.Message != nil && s.Message.Payload != nil && s.Message.Payload.DependencyProof != nil
}

func fromWire(e *envelope) (*all.SignedExecutionPayloadEnvelope, error) {
	m := e.Message
	if m == nil || m.Payload == nil || m.ExecutionRequests == nil || m.Payload.BaseFeePerGas == nil || len(m.Payload.DependencyProof) > 1<<20 {
		return nil, errors.New("invalid RC3 envelope")
	}
	p := m.Payload
	view := &gloas.SignedExecutionPayloadEnvelope{Signature: e.Signature, Message: &gloas.ExecutionPayloadEnvelope{
		BuilderIndex: m.BuilderIndex, BeaconBlockRoot: m.BeaconBlockRoot, ParentBeaconBlockRoot: m.ParentBeaconBlockRoot, ExecutionRequests: m.ExecutionRequests,
		Payload: &gloas.ExecutionPayload{
			ParentHash:      p.ParentHash,
			FeeRecipient:    p.FeeRecipient,
			StateRoot:       p.StateRoot,
			ReceiptsRoot:    p.ReceiptsRoot,
			LogsBloom:       p.LogsBloom,
			PrevRandao:      p.PrevRandao,
			BlockNumber:     p.BlockNumber,
			GasLimit:        p.GasLimit,
			GasUsed:         p.GasUsed,
			Timestamp:       p.Timestamp,
			ExtraData:       p.ExtraData,
			BaseFeePerGas:   p.BaseFeePerGas,
			BlockHash:       p.BlockHash,
			Transactions:    p.Transactions,
			Withdrawals:     p.Withdrawals,
			BlobGasUsed:     p.BlobGasUsed,
			ExcessBlobGas:   p.ExcessBlobGas,
			BlockAccessList: p.BlockAccessList,
			SlotNumber:      p.SlotNumber,
		}}}
	out := &all.SignedExecutionPayloadEnvelope{Version: spec.DataVersionGloas}
	if err := out.FromView(view); err != nil {
		return nil, err
	}
	// An explicit empty ByteList is distinct from legacy Gloas.
	out.Message.Payload.DependencyProof = append([]byte{}, p.DependencyProof...)
	return out, nil
}

func toWire(s *all.SignedExecutionPayloadEnvelope) (*envelope, error) {
	if !Extended(s) || len(s.Message.Payload.DependencyProof) > 1<<20 {
		return nil, errors.New("missing or oversized RC3 proof field")
	}
	view, err := s.ToView()
	if err != nil {
		return nil, err
	}
	m := view.(*gloas.SignedExecutionPayloadEnvelope).Message
	if m == nil || m.ExecutionRequests == nil || m.Payload == nil {
		return nil, errors.New("incomplete RC3 payload")
	}
	p := m.Payload
	return &envelope{Signature: s.Signature, Message: &message{BuilderIndex: m.BuilderIndex, BeaconBlockRoot: m.BeaconBlockRoot, ParentBeaconBlockRoot: m.ParentBeaconBlockRoot, ExecutionRequests: m.ExecutionRequests,
		Payload: &pq.ExecutionPayloadCurrent{
			ParentHash:      p.ParentHash,
			FeeRecipient:    p.FeeRecipient,
			StateRoot:       p.StateRoot,
			ReceiptsRoot:    p.ReceiptsRoot,
			LogsBloom:       p.LogsBloom,
			PrevRandao:      p.PrevRandao,
			BlockNumber:     p.BlockNumber,
			GasLimit:        p.GasLimit,
			GasUsed:         p.GasUsed,
			Timestamp:       p.Timestamp,
			ExtraData:       p.ExtraData,
			BaseFeePerGas:   p.BaseFeePerGas,
			BlockHash:       p.BlockHash,
			Transactions:    p.Transactions,
			Withdrawals:     p.Withdrawals,
			BlobGasUsed:     p.BlobGasUsed,
			ExcessBlobGas:   p.ExcessBlobGas,
			BlockAccessList: p.BlockAccessList,
			SlotNumber:      p.SlotNumber,
			DependencyProof: s.Message.Payload.DependencyProof,
		}}}, nil
}

func DecodeJSON(raw []byte) (*all.SignedExecutionPayloadEnvelope, error) {
	// Reject an absent proof field before the shared JSON decoder can turn
	// a missing list into an empty one.
	var meta struct {
		Signature *phase0.BLSSignature `json:"signature"`
		Message   struct {
			Payload struct {
				Proof *string `json:"dependency_proof"`
			} `json:"payload"`
		} `json:"message"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, err
	}
	proof := meta.Message.Payload.Proof
	if meta.Signature == nil || proof == nil || len(*proof) > 2+(2<<20) || len(*proof) < 2 || (*proof)[:2] != "0x" || len(*proof)%2 != 0 {
		return nil, errors.New("invalid RC3 proof or signature")
	}
	var e envelope
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil, err
	}
	return fromWire(&e)
}
func EncodeJSON(s *all.SignedExecutionPayloadEnvelope) ([]byte, error) {
	if !Extended(s) {
		return s.MarshalJSON()
	}
	e, err := toWire(s)
	if err != nil {
		return nil, err
	}
	return json.Marshal(e)
}

// SizeSSZ accounts for the proof offset even on blocks with an empty proof.
func SizeSSZ(ds *dynssz.DynSsz, s *all.SignedExecutionPayloadEnvelope) (int, error) {
	if !Extended(s) {
		return ds.SizeSSZ(s)
	}
	e, err := toWire(s)
	if err != nil {
		return 0, err
	}
	return ds.SizeSSZ(e)
}

func EncodeSSZ(ds *dynssz.DynSsz, s *all.SignedExecutionPayloadEnvelope) ([]byte, error) {
	if !Extended(s) {
		return ds.MarshalSSZ(s)
	}
	e, err := toWire(s)
	if err != nil {
		return nil, err
	}
	return ds.MarshalSSZ(e)
}
func DecodeSSZ(ds *dynssz.DynSsz, raw []byte) (*all.SignedExecutionPayloadEnvelope, error) {
	var e envelope
	if err := ds.UnmarshalSSZ(&e, raw); err != nil {
		return nil, err
	}
	return fromWire(&e)
}
