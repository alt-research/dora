package services

import (
	"github.com/ethereum/go-ethereum/common"
	"testing"

	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	pqs "github.com/ethpandaops/go-eth2-client/spec/pq"
)

func TestPQBlockSeparatesParentRequestsCurrentPayloadAndConsensus(t *testing.T) {
	parent := &all.ExecutionRequests{ValidatorPreregistrations: []*pqs.ValidatorPreregistrationRequest{{PublicKey: pqs.XMSSPubKey{1}, VRFRoot: phase0.Root{3}}}}
	current := &all.ExecutionRequests{BuilderPreregistrations: []*pqs.BuilderPreregistrationRequest{{PublicKey: pqs.XMSSPubKey{2}}}, VoluntaryExits: []*pqs.VoluntaryExitRequest{{PublicKey: pqs.XMSSPubKey{4}}}}
	b := &CombinedBlockResponse{Root: phase0.Root{5}, Orphaned: true, Block: &all.SignedBeaconBlock{Version: spec.DataVersionPQ, Message: &all.BeaconBlock{Slot: 123, ProposerIndex: 7, Body: &all.BeaconBlockBody{ParentExecutionRequests: parent, AttestationProof: []byte{8, 9}}}}}
	unavailable := PQBlockFromResponse(b, pqc.PrivateProfile)
	if unavailable.PayloadAvailable || unavailable.Aggregation != nil || unavailable.Consensus == nil || unavailable.Consensus.AttestationProofBytes != 2 || unavailable.ParentRequestCount != 1 || !unavailable.Orphaned {
		t.Fatalf("late envelope: %+v", unavailable)
	}
	b.Payload = &all.SignedExecutionPayloadEnvelope{Message: &all.ExecutionPayloadEnvelope{BeaconBlockRoot: b.Root, Payload: &all.ExecutionPayload{Version: spec.DataVersionPQ, BlockNumber: 10, BlockHash: phase0.Hash32{6}}, ExecutionRequests: current}}
	available := PQBlockFromResponse(b, pqc.PrivateProfile)
	if !available.PayloadAvailable || available.Slot != 123 || available.ExecutionNumber != 10 || available.Aggregation.Status != "no_dependencies" {
		t.Fatalf("late envelope not repaired: %+v", available)
	}
	if available.RequestCount != 2 || available.ParentRequestCount != 1 || len(available.Requests) != 2 || available.ParentRequests[0].Key == available.Requests[0].Key {
		t.Fatalf("request provenance lost: %+v", available)
	}
	if available.Consensus.SignatureBytes != 2404 || available.Consensus.LeafIndex != 0 || available.Commitments != nil {
		t.Fatalf("invented signature verification: %+v", available.Consensus)
	}
	unknown := PQBlockFromResponse(b, "new-profile")
	if unknown.Aggregation.Status != "unsupported" {
		t.Fatal("unknown profile guessed")
	}
}

func TestPQUnavailableResponsesAndBoundedPublicRequestRows(t *testing.T) {
	for _, b := range []*CombinedBlockResponse{nil, {}, {Block: &all.SignedBeaconBlock{}}} {
		if out := PQBlockFromResponse(b, pqc.PrivateProfile); out.Error == "" || out.PayloadAvailable {
			t.Fatalf("missing data: %+v", out)
		}
	}
	requests := &all.ExecutionRequests{}
	for i := 0; i < 140; i++ {
		requests.VoluntaryExits = append(requests.VoluntaryExits, &pqs.VoluntaryExitRequest{PublicKey: pqs.XMSSPubKey{byte(i)}})
	}
	rows, count := publicPQRequests(requests)
	if len(rows) != 128 || count != 140 {
		t.Fatalf("unbounded requests: %d/%d", len(rows), count)
	}
}

func TestPQCanonicalPayloadStateDoesNotConfuseBeaconFinalityWithELInclusion(t *testing.T) {
	canonical := common.HexToHash("0x01")
	losing := common.HexToHash("0x02")
	if canonicalPayloadStatus(canonical, losing) != "orphaned" || canonicalPayloadStatus(canonical, canonical) != "canonical" || canonicalPayloadStatus(common.Hash{}, canonical) != "unavailable" {
		t.Fatal("canonical execution mapping lost")
	}
	b := &CombinedBlockResponse{Root: phase0.Root{1}, Block: &all.SignedBeaconBlock{Message: &all.BeaconBlock{Body: &all.BeaconBlockBody{}}}, Payload: &all.SignedExecutionPayloadEnvelope{Message: &all.ExecutionPayloadEnvelope{BeaconBlockRoot: phase0.Root{2}, Payload: &all.ExecutionPayload{}}}}
	out := PQBlockFromResponse(b, pqc.PrivateProfile)
	if out.PayloadAvailable || out.Aggregation != nil || out.Error == "" {
		t.Fatal("wrong-root envelope presented as evidence")
	}
}

func TestPublic8288BLSAndEnvelopeBinding(t *testing.T) {
	root := phase0.Root{5}
	bid := &all.SignedExecutionPayloadBid{Signature: phase0.BLSSignature{44}, Message: &all.ExecutionPayloadBid{Slot: 32, BlockHash: phase0.Hash32{3}, BuilderIndex: 14}}
	beacon := &all.SignedBeaconBlock{Version: spec.DataVersionGloas, Message: &all.BeaconBlock{Slot: 32, Body: &all.BeaconBlockBody{SignedExecutionPayloadBid: bid}}}
	p := &all.ExecutionPayload{Version: spec.DataVersionGloas, BlockHash: bid.Message.BlockHash, SlotNumber: 32, DependencyProof: []byte{}}
	env := &all.SignedExecutionPayloadEnvelope{Version: spec.DataVersionGloas, Signature: phase0.BLSSignature{55}, Message: &all.ExecutionPayloadEnvelope{BeaconBlockRoot: root, BuilderIndex: 14, Payload: p}}
	env.Message.ExecutionRequests = &all.ExecutionRequests{Version: spec.DataVersionGloas}
	requestsRoot, err := env.Message.ExecutionRequests.HashTreeRoot()
	if err != nil {
		t.Fatal(err)
	}
	bid.Message.ExecutionRequestsRoot = requestsRoot
	b := &CombinedBlockResponse{Root: root, Block: beacon, Payload: env}
	out := PQBlockFromResponse(b, pqc.PublicProfile)
	if out.Error != "" || out.Consensus != nil || !out.PayloadAvailable || out.EnvelopeSignature.Family != "BLS" || out.BuilderBid.Signature.Family != "BLS" {
		t.Fatalf("BLS identity lost: %+v", out)
	}
	for name, mutate := range map[string]func(){
		"root":                func() { env.Message.BeaconBlockRoot[0]++ },
		"parent":              func() { env.Message.ParentBeaconBlockRoot[0]++ },
		"builder":             func() { env.Message.BuilderIndex++ },
		"execution hash":      func() { p.BlockHash[0]++ },
		"payload slot":        func() { p.SlotNumber++ },
		"bid slot":            func() { bid.Message.Slot++ },
		"fork":                func() { env.Version = spec.DataVersionPQ },
		"proof missing":       func() { p.DependencyProof = nil },
		"parent bid":          func() { bid.Message.ParentBlockRoot[0]++ },
		"execution parent":    func() { p.ParentHash[0]++ },
		"randomness":          func() { p.PrevRandao[0]++ },
		"gas":                 func() { p.GasLimit++ },
		"requests missing":    func() { env.Message.ExecutionRequests = nil },
		"wrong requests fork": func() { env.Message.ExecutionRequests = &all.ExecutionRequests{Version: spec.DataVersionPQ} },
		"requests root":       func() { bid.Message.ExecutionRequestsRoot[0]++ },
	} {
		oldEnv, oldMsg, oldPayload, oldBid := *env, *env.Message, *p, *bid.Message
		mutate()
		if got := PQBlockFromResponse(b, pqc.PublicProfile); got.Error == "" || got.PayloadAvailable || got.Aggregation != nil {
			t.Fatalf("%s accepted an unbound payload %+v", name, got)
		}
		*env, *env.Message, *p, *bid.Message = oldEnv, oldMsg, oldPayload, oldBid
	}
}
