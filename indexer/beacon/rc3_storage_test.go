package beacon

import (
	"testing"

	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/utils"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

func TestPublic8288EnvelopeStorage(t *testing.T) {
	old := utils.Config
	defer func() { utils.Config = old }()
	utils.Config = &types.Config{}
	for _, asJSON := range []bool{true, false} {
		utils.Config.KillSwitch.DisableSSZEncoding = asJSON
		for _, compressed := range []bool{true, false} {
			for _, proof := range [][]byte{nil, {}, {9, 8, 7}} {
				s := &all.SignedExecutionPayloadEnvelope{Version: spec.DataVersionGloas, Signature: phase0.BLSSignature{4}, Message: &all.ExecutionPayloadEnvelope{Version: spec.DataVersionGloas, ExecutionRequests: &all.ExecutionRequests{Version: spec.DataVersionGloas}, BeaconBlockRoot: phase0.Root{7}, Payload: &all.ExecutionPayload{Version: spec.DataVersionGloas, BaseFeePerGas: uint256.NewInt(1), DependencyProof: proof}}}
				version, wire, err := MarshalVersionedSignedExecutionPayloadEnvelopeSSZ(dynssz.NewDynSsz(nil), s, compressed)
				require.NoError(t, err)
				require.Equal(t, proof != nil, version&publicEnvelopeFlag != 0)
				restored, err := UnmarshalVersionedSignedExecutionPayloadEnvelopeSSZ(dynssz.NewDynSsz(nil), version, wire)
				require.NoError(t, err)
				require.Equal(t, proof, restored.Message.Payload.DependencyProof)
				require.Equal(t, s.Signature, restored.Signature)
				if proof != nil {
					_, err = UnmarshalVersionedSignedExecutionPayloadEnvelopeSSZ(dynssz.NewDynSsz(nil), version-uint64(spec.DataVersionGloas)+uint64(spec.DataVersionPQ), wire)
					require.Error(t, err)
				}
			}
		}
	}
}
