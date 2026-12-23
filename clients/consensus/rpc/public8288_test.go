package rpc

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/ethpandaops/dora/clients/consensus/rc3"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func TestPublic8288LighthouseLookup(t *testing.T) {
	root := phase0.Root{1}
	var step atomic.Int32
	signed := &all.SignedExecutionPayloadEnvelope{Version: spec.DataVersionGloas, Signature: phase0.BLSSignature{4}, Message: &all.ExecutionPayloadEnvelope{Version: spec.DataVersionGloas, ExecutionRequests: &all.ExecutionRequests{Version: spec.DataVersionGloas}, BeaconBlockRoot: root, Payload: &all.ExecutionPayload{Version: spec.DataVersionGloas, BaseFeePerGas: uint256.NewInt(1), DependencyProof: []byte{0x11, 0x22}}}}
	data, err := rc3.EncodeJSON(signed)
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := step.Load()
		if r.URL.Path == "/eth/v1/config/spec" {
			network := "8288002"
			if n == 1 {
				network = "8288001"
			}
			fmt.Fprintf(w, `{"data":{"CONSENSUS_PROFILE":"eth2030-8288-p0-v6","GLOAS_FORK_VERSION":"0x82880006","GLOAS_FORK_EPOCH":"0","DEPOSIT_CHAIN_ID":"8288002","DEPOSIT_NETWORK_ID":"%s"}}`, network)
			return
		}
		if r.Header.Get("Accept") != "application/json" || n != 5 && r.URL.Path != fmt.Sprintf("/eth/v1/beacon/execution_payload_envelopes/0x%x", signed.Message.BeaconBlockRoot[:]) {
			t.Errorf("unexpected request %s", r.URL)
		}
		if n == 2 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		v := "gloas"
		if n == 3 {
			v = "pq"
		}
		fmt.Fprintf(w, `{"version":"%s","data":%s}`, v, data)
	}))
	defer server.Close()
	client := &BeaconClient{endpoint: server.URL}
	step.Store(1)
	_, err = client.GetConfigSpecs(t.Context())
	require.Error(t, err)
	step.Store(2)
	_, err = client.GetConfigSpecs(t.Context())
	require.NoError(t, err)
	result, err := client.GetExecutionPayloadByBlockroot(t.Context(), root)
	require.NoError(t, err)
	require.Nil(t, result)
	step.Store(3)
	_, err = client.GetExecutionPayloadByBlockroot(t.Context(), root)
	require.Error(t, err)
	step.Store(4)
	result, err = client.GetExecutionPayloadByBlockroot(t.Context(), root)
	require.NoError(t, err)
	require.Equal(t, signed.Message.Payload.DependencyProof, result.Message.Payload.DependencyProof)
	// Request the same path with a different expected root and retain the old response.
	step.Store(5)
	root[0] = 2
	_, err = client.GetExecutionPayloadByBlockroot(t.Context(), root)
	require.ErrorContains(t, err, "wrong RC3 envelope root")
}

func TestPublic8288SpecIsolation(t *testing.T) {
	valid := map[string]any{"CONSENSUS_PROFILE": rc3.Profile, "GLOAS_FORK_VERSION": "0x82880006", "GLOAS_FORK_EPOCH": "0", "DEPOSIT_CHAIN_ID": "8288002", "DEPOSIT_NETWORK_ID": "8288002", "PQ_FORK_EPOCH": "18446744073709551615"}
	on, err := public8288Spec(valid)
	require.NoError(t, err)
	require.True(t, on)
	for name, value := range map[string]string{"CONSENSUS_PROFILE": "", "GLOAS_FORK_VERSION": "0x01000000", "GLOAS_FORK_EPOCH": "1", "DEPOSIT_CHAIN_ID": "1", "HEZE_FORK_EPOCH": "0", "EIP7805_FORK_EPOCH": "1", "EIP8483_FORK_EPOCH": "40", "PQ_FORK_EPOCH": "0"} {
		old := valid[name]
		valid[name] = value
		_, err = public8288Spec(valid)
		require.Error(t, err, name)
		valid[name] = old
	}
	on, err = public8288Spec(map[string]any{"CONSENSUS_PROFILE": "eip8288-7188434f-pq780d3d1f-il-v1", "PQ_FORK_EPOCH": "0"})
	require.NoError(t, err)
	require.False(t, on)
}
