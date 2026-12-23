package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/ethpandaops/dora/clients/consensus/rc3"
	clrpc "github.com/ethpandaops/dora/clients/consensus/rpc"
	elrpc "github.com/ethpandaops/dora/clients/execution/rpc"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

// TestPublic01LiveEnvelope is read-only. A fixed slot makes two independent
// client runs comparable without racing the latest head or the sender.
func TestPublic01LiveEnvelope(t *testing.T) {
	clURL := strings.TrimRight(os.Getenv("DORA_RC3_BEACON_URL"), "/")
	elURL := os.Getenv("DORA_RC3_EL_URL")
	slotText := os.Getenv("DORA_RC3_SLOT")
	if clURL == "" && elURL == "" && slotText == "" {
		t.Skip("requires public-01 beacon and execution endpoints and a finalized nonempty slot")
	}
	require.NotEmpty(t, clURL)
	require.NotEmpty(t, elURL)
	slot, err := strconv.ParseUint(slotText, 10, 64)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	logger := logrus.New()
	cl, err := clrpc.NewBeaconClient("public-01", clURL, nil, nil, false, logger)
	require.NoError(t, err)
	config, err := cl.GetConfigSpecs(ctx)
	require.NoError(t, err)
	require.Equal(t, pqc.PublicProfile, config["CONSENSUS_PROFILE"])
	require.NoError(t, cl.Initialize(ctx))
	genesis, err := cl.GetGenesis(ctx)
	require.NoError(t, err)
	require.NotNil(t, genesis)
	require.Equal(t, common.HexToHash("0x333df897d846f16a4ea7862754dfb0b89934def29c41d607b99dfe8a799936f0"), common.Hash(genesis.GenesisValidatorsRoot))
	final, err := cl.GetFinalityCheckpoints(ctx)
	require.NoError(t, err)
	require.NotNil(t, final)
	require.NotNil(t, final.Finalized)
	checkpoint, err := cl.GetBlockHeaderByBlockroot(ctx, final.Finalized.Root)
	require.NoError(t, err)
	require.NotNil(t, checkpoint)
	require.True(t, checkpoint.Canonical)
	require.Equal(t, final.Finalized.Root, checkpoint.Root)
	require.Less(t, slot, uint64(checkpoint.Header.Message.Slot))
	header, err := cl.GetBlockHeaderBySlot(ctx, phase0.Slot(slot))
	require.NoError(t, err)
	require.NotNil(t, header)
	require.True(t, header.Canonical)
	require.Equal(t, slot, uint64(header.Header.Message.Slot))
	block, err := cl.GetBlockBodyByBlockroot(ctx, header.Root)
	require.NoError(t, err)
	require.NotNil(t, block)
	require.Equal(t, header.Header.Signature, block.Signature)
	env, err := cl.GetExecutionPayloadByBlockroot(ctx, header.Root)
	require.NoError(t, err)
	require.NotNil(t, env)
	b := &CombinedBlockResponse{Root: header.Root, Header: header.Header, Block: block, Payload: env}
	require.NoError(t, ValidatePublicEnvelope(b))
	evidence := PQBlockFromResponse(b, pqc.PublicProfile)
	require.Empty(t, evidence.Error)
	require.Equal(t, slot, evidence.Slot)
	require.Equal(t, "aggregate", evidence.Aggregation.Status)
	require.Positive(t, evidence.Aggregation.ProofBytes)
	require.NotEqual(t, phase0.BLSSignature{}, env.Signature)
	// Require the node's actual SSZ bytes, including its signature and proof.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/eth/v1/beacon/execution_payload_envelopes/0x%x", clURL, header.Root[:]), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/octet-stream")
	response, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, 200, response.StatusCode)
	ssz, err := rc3.EncodeSSZ(dynssz.NewDynSsz(config), env)
	require.NoError(t, err)
	raw, err := io.ReadAll(io.LimitReader(response.Body, int64(len(ssz))+1))
	require.NoError(t, err)
	require.True(t, bytes.Equal(ssz, raw), "Lighthouse SSZ and the Dora JSON projection differ")
	el, err := elrpc.NewExecutionClient("public-01", elURL, nil, nil, logger)
	require.NoError(t, err)
	require.NoError(t, el.Initialize(ctx))
	defer el.GetEthClient().Close()
	genesisHash, err := el.GetPQCanonicalHash(ctx, 0)
	require.NoError(t, err)
	require.Equal(t, common.HexToHash("0x877c98ab8270e784505e0b135bba22b1d0db6b12bdd31f3054c18a7e26fecffd"), genesisHash)
	payload := env.Message.Payload
	id := common.Hash(payload.BlockHash)
	canonical, err := el.GetPQCanonicalHash(ctx, payload.BlockNumber)
	require.NoError(t, err)
	require.Equal(t, id, canonical)
	full, err := el.GetPQHeaderJSON(ctx, id)
	require.NoError(t, err)
	var h types.Header
	require.NoError(t, json.Unmarshal(full, &h))
	require.Equal(t, payload.BlockNumber, h.Number.Uint64())
	require.Equal(t, common.Hash(payload.ParentHash), h.ParentHash)
	require.Equal(t, payload.Timestamp, h.Time)
	require.Equal(t, payload.GasLimit, h.GasLimit)
	withdrawals := make([]*types.Withdrawal, len(payload.Withdrawals))
	for i, w := range payload.Withdrawals {
		withdrawals[i] = &types.Withdrawal{Index: uint64(w.Index), Validator: uint64(w.ValidatorIndex), Address: common.Address(w.Address), Amount: uint64(w.Amount)}
	}
	exported, err := pqc.BuildBlockExport(pqc.PublicProfile, full, id, common.HexToHash(evidence.BuilderBid.BlockHash), payloadWires(payload), payload.DependencyProof, withdrawals)
	require.NoError(t, err)
	summary, err := el.GetPublicAggregation(ctx, id)
	if err != nil {
		var remote rpc.Error
		require.ErrorAs(t, err, &remote)
		require.Equal(t, -32601, remote.ErrorCode())
		t.Log("pre-upgrade EL summary unavailable")
	} else {
		require.Equal(t, "match", pqc.CheckPublicSummary(summary, id, payload.BlockNumber, evidence.Aggregation))
	}
	t.Logf("slot=%d root=%#x EL=%s RLP=%d transactions=%d claims=%d proofBytes=%d proofHash=%s", slot, header.Root[:], id, len(exported.RLP), len(payload.Transactions), evidence.Aggregation.ClaimCount, evidence.Aggregation.ProofBytes, evidence.Aggregation.ProofHash)
}
