package rc3

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

func TestGloasPublicCodec(t *testing.T) {
	ds := dynssz.NewDynSsz(nil)
	for _, proof := range [][]byte{{}, {1, 2, 3}, bytes.Repeat([]byte{7}, 1<<20)} {
		p := &all.ExecutionPayload{Version: spec.DataVersionGloas, BlockNumber: 11607, SlotNumber: 11607, BlockHash: phase0.Hash32{3}, DependencyProof: proof, Transactions: []bellatrix.Transaction{{6, 7}}, BaseFeePerGas: uint256.NewInt(1)}
		env := &all.SignedExecutionPayloadEnvelope{Version: spec.DataVersionGloas, Signature: phase0.BLSSignature{7}, Message: &all.ExecutionPayloadEnvelope{Version: spec.DataVersionGloas, ExecutionRequests: &all.ExecutionRequests{Version: spec.DataVersionGloas}, Payload: p, BeaconBlockRoot: phase0.Root{1}, ParentBeaconBlockRoot: phase0.Root{2}, BuilderIndex: 21}}
		raw, e := EncodeJSON(env)
		require.NoError(t, e)
		require.Contains(t, string(raw[:min(2600, len(raw))]), "dependency_proof")
		restored, e := DecodeJSON(raw)
		require.NoError(t, e)
		require.Equal(t, proof, restored.Message.Payload.DependencyProof)
		require.Equal(t, spec.DataVersionGloas, restored.Message.ExecutionRequests.Version)
		require.Equal(t, env.Signature, restored.Signature)
		_, e = DecodeJSON(bytes.Replace(raw, []byte("dependency_proof"), []byte("other"), 1))
		require.Error(t, e)
		wire, e := EncodeSSZ(ds, restored)
		require.NoError(t, e)
		// Gloas signed fixed part = offset + BLS signature. The 20th field
		// adds one 4-byte offset to the standard 540-byte payload fixed part.
		require.Equal(t, uint32(100), binary.LittleEndian.Uint32(wire))
		require.Equal(t, uint32(80), binary.LittleEndian.Uint32(wire[100:]))
		require.Equal(t, uint32(544), binary.LittleEndian.Uint32(wire[180+436:]))
		start := int(binary.LittleEndian.Uint32(wire[180+540:])) + 180
		require.Equal(t, proof, wire[start:start+len(proof)])
		decoded, e := DecodeSSZ(ds, wire)
		require.NoError(t, e)
		require.Equal(t, proof, decoded.Message.Payload.DependencyProof)
		require.Equal(t, spec.DataVersionGloas, decoded.Message.ExecutionRequests.Version)
		require.Equal(t, p.Transactions, decoded.Message.Payload.Transactions)
		require.Equal(t, env.Signature, decoded.Signature)
		require.Equal(t, env.Message.BeaconBlockRoot, decoded.Message.BeaconBlockRoot)
		require.Equal(t, env.Message.BuilderIndex, decoded.Message.BuilderIndex)
		_, e = DecodeSSZ(ds, wire[:110])
		require.Error(t, e)
		p.DependencyProof = make([]byte, (1<<20)+1)
		_, e = EncodeSSZ(ds, env)
		require.Error(t, e)
		p.DependencyProof = nil
		require.False(t, Extended(env))
		legacy, e := EncodeSSZ(ds, env)
		require.NoError(t, e)
		require.Equal(t, len(wire)-4-len(proof), len(legacy))
	}
}
