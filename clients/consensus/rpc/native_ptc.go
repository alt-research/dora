package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ethpandaops/dora/clients/consensus/rpc/eventstream"

	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

const MaxNativePTCJSON = 8192

// NativePTCMessage retains the complete public object, not a synthetic BLS aggregate.
// An SSE observation does not itself establish independent cryptographic validity.
type NativePTCMessage struct {
	Message    *pq.PayloadAttestationMessageV022
	SignedJSON []byte
	Seen       time.Time
}

func parseNativePTCEvent(data []byte) (*NativePTCMessage, error) {
	if len(data) == 0 || len(data) > MaxNativePTCJSON {
		return nil, fmt.Errorf("native PTC event size differs")
	}
	var envelope struct {
		Version string          `json:"version"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}
	if envelope.Version != "pq" || len(envelope.Data) == 0 {
		return nil, fmt.Errorf("explicit PQ PTC event required")
	}
	var message pq.PayloadAttestationMessageV022
	if err := json.Unmarshal(envelope.Data, &message); err != nil {
		return nil, err
	}
	if message.Data == nil {
		return nil, fmt.Errorf("PTC data missing")
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, envelope.Data); err != nil {
		return nil, err
	}
	return &NativePTCMessage{Message: &message, SignedJSON: compact.Bytes()}, nil
}

func (bs *BeaconStream) processNativePTCEvent(evt eventstream.StreamEvent) {
	seen := time.Now()
	message, err := parseNativePTCEvent([]byte(evt.Data()))
	if err != nil {
		bs.logger.Warnf("native PTC event decode failed: %v", err)
		return
	}
	message.Seen = seen
	select {
	case bs.EventChan <- &BeaconStreamEvent{Event: StreamNativePTCEvent, Data: message}:
	case <-bs.ctx.Done():
	}
}
