package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethpandaops/dora/clients/consensus/rc3"
	clrpc "github.com/ethpandaops/dora/clients/consensus/rpc"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

// The P0 transactions and proof are the pinned cross-client vector. The
// transport, bid and BLS signature are test inputs, separate from live reads.
func TestPublic8288PinnedEnvelopeReplay(t *testing.T) {
	const base = "../pqc/testdata/rc3/"
	raw, err := os.ReadFile(base + "vectors.json")
	require.NoError(t, err)
	var vector struct {
		Cases []struct{ Wire string }
		Proof string `json:"dependency_proof_hash"`
		Union string `json:"block_deps_hash"`
	}
	require.NoError(t, json.Unmarshal(raw, &vector))
	proof, err := os.ReadFile(base + "v6.proof")
	require.NoError(t, err)
	root := phase0.Root{1}
	payload := &all.ExecutionPayload{Version: spec.DataVersionGloas, BaseFeePerGas: uint256.NewInt(1), SlotNumber: 9, BlockHash: phase0.Hash32{8}, ParentHash: phase0.Hash32{7}, GasLimit: 30000000, DependencyProof: proof}
	for _, c := range vector.Cases {
		payload.Transactions = append(payload.Transactions, bellatrix.Transaction(common.FromHex(c.Wire)))
	}
	requests := &all.ExecutionRequests{Version: spec.DataVersionGloas}
	requestRoot, err := requests.HashTreeRoot()
	require.NoError(t, err)
	env := &all.SignedExecutionPayloadEnvelope{Version: spec.DataVersionGloas, Signature: phase0.BLSSignature{7}, Message: &all.ExecutionPayloadEnvelope{Version: spec.DataVersionGloas, BeaconBlockRoot: root, ParentBeaconBlockRoot: phase0.Root{2}, Payload: payload, ExecutionRequests: requests, BuilderIndex: 14}}
	encoded, err := rc3.EncodeJSON(env)
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/eth/v1/config/spec":
			fmt.Fprint(w, `{"data":{"CONSENSUS_PROFILE":"eth2030-8288-p0-v6","GLOAS_FORK_VERSION":"0x82880006","GLOAS_FORK_EPOCH":"0","DEPOSIT_CHAIN_ID":"8288002","DEPOSIT_NETWORK_ID":"8288002"}}`)
		case fmt.Sprintf("/eth/v1/beacon/execution_payload_envelopes/0x%x", root[:]):
			fmt.Fprintf(w, `{"version":"gloas","data":%s}`, encoded)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := clrpc.NewBeaconClient("test", server.URL, nil, nil, false, logrus.New())
	require.NoError(t, err)
	config, err := client.GetConfigSpecs(t.Context())
	require.NoError(t, err)
	got, err := client.GetExecutionPayloadByBlockroot(t.Context(), root)
	require.NoError(t, err)
	ds := dynssz.NewDynSsz(config)
	ssz, err := rc3.EncodeSSZ(ds, got)
	require.NoError(t, err)
	restored, err := rc3.DecodeSSZ(ds, ssz)
	require.NoError(t, err)
	bid := &all.SignedExecutionPayloadBid{Message: &all.ExecutionPayloadBid{Slot: 9, BuilderIndex: 14, ParentBlockRoot: env.Message.ParentBeaconBlockRoot, ParentBlockHash: payload.ParentHash, GasLimit: payload.GasLimit, BlockHash: payload.BlockHash, ExecutionRequestsRoot: requestRoot}}
	block := &all.SignedBeaconBlock{Version: spec.DataVersionGloas, Message: &all.BeaconBlock{Slot: 9, ParentRoot: env.Message.ParentBeaconBlockRoot, Body: &all.BeaconBlockBody{SignedExecutionPayloadBid: bid}}}
	result := PQBlockFromResponse(&CombinedBlockResponse{Root: root, Block: block, Payload: restored}, pqc.PublicProfile)
	require.Empty(t, result.Error)
	require.Equal(t, "aggregate", result.Aggregation.Status)
	require.Equal(t, common.HexToHash(vector.Proof).Hex(), result.Aggregation.ProofHash)
	require.Equal(t, common.HexToHash(vector.Union).Hex(), result.Aggregation.DependenciesHash)
	require.Equal(t, uint64(16), result.Aggregation.ClaimCount)
	require.Equal(t, uint64(2), result.Aggregation.InlineCount)
	require.Equal(t, proof, restored.Message.Payload.DependencyProof)
}
