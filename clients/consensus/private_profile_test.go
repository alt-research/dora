package consensus

import (
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestPrivateProfileAndLegacyHezeAliasReachIndexerSpec(t *testing.T) {
	chain := &ChainSpec{}
	require.NoError(t, chain.ParseAdditive(map[string]any{"CONSENSUS_PROFILE": "pq8288-87000095-sighash-v1", "EIP7805_FORK_EPOCH": uint64(0), "EIP7805_FORK_VERSION": phase0.Version{0x12, 0x34, 0x56, 0x78}}))
	require.Equal(t, phase0.Version{0x12, 0x34, 0x56, 0x78}, (&ChainState{specs: chain}).GetForkVersionAtEpoch(1))
	raw, err := yaml.Marshal(chain)
	require.NoError(t, err)
	var spec map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &spec))
	all.ConfigureCurrentPQSSZ(spec)
	require.Equal(t, uint64(1), spec[all.CurrentPQSpec], "typed ChainSpec must retain the selector before SSZ caching/hashing")
}
