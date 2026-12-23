package consensus

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func TestNativeSpecSnapshotRetainsPTCAndProfileForStateCache(t *testing.T) {
	for _, preset := range []string{"minimal", "mainnet"} {
		t.Run(preset, func(t *testing.T) {
			raw, err := os.ReadFile("../../pq-go-eth2-client/spec/pq/testdata/native022/" + preset + "/spec.json")
			require.NoError(t, err)
			var input map[string]any
			require.NoError(t, json.Unmarshal(raw, &input))
			// Spec() exposes parsed numeric constants; reproduce that public snapshot.
			for key, value := range input {
				if text, ok := value.(string); ok {
					var n uint64
					if json.Unmarshal([]byte(text), &n) == nil {
						input[key] = n
					}
				}
			}
			input["PQ_FORK_EPOCH"] = uint64(0)
			spec := &ChainSpec{}
			require.NoError(t, spec.ParseAdditive(input))
			size := uint64(32)
			if preset == "minimal" {
				size = 8
			}
			require.Equal(t, size, spec.PtcSizePq)
			require.Equal(t, size, spec.PtcSizeAtEpoch(0))
			encoded, err := yaml.Marshal(spec)
			require.NoError(t, err)
			var snapshot map[string]any
			require.NoError(t, yaml.Unmarshal(encoded, &snapshot))
			all.ConfigureCurrentPQSSZ(snapshot)
			require.Equal(t, uint64(2), snapshot[all.CurrentPQSpec])
			ds := dynssz.NewDynSsz(snapshot)
			compressed, err := os.ReadFile("../../pq-go-eth2-client/spec/pq/testdata/native022/" + preset + "/BeaconState.pattern.ssz.gz")
			require.NoError(t, err)
			reader, err := gzip.NewReader(bytes.NewReader(compressed))
			require.NoError(t, err)
			wire, err := io.ReadAll(reader)
			require.NoError(t, err)
			require.NoError(t, reader.Close())
			state := &all.BeaconState{Version: version.DataVersionPQ}
			require.NoError(t, ds.UnmarshalSSZ(state, wire))
			require.Len(t, state.PTCWindow[0], int(size))
			encoded, err = ds.MarshalSSZ(state)
			require.NoError(t, err)
			require.Equal(t, wire, encoded)
			before := spec.PtcSize
			spec.ConsensusProfile = "pq8288-87000095-sighash-v1"
			require.Equal(t, before, spec.PtcSizeAtEpoch(phase0.Epoch(0)))
		})
	}
}

func TestPublicProfileSpecMismatch(t *testing.T) {
	var public, ordinary ChainSpec
	public.ConsensusProfile = "eth2030-8288-p0-v6"
	for _, pair := range [][2]*ChainSpec{{&public, &ordinary}, {&ordinary, &public}, {&public, &public}} {
		issues, err := pair[0].CheckMismatch(pair[1])
		require.NoError(t, err)
		mismatch := false
		for _, issue := range issues {
			if issue.Name == "CONSENSUS_PROFILE" && issue.Severity == "error" {
				mismatch = true
			}
		}
		require.Equal(t, pair[0] != pair[1], mismatch)
	}
}
