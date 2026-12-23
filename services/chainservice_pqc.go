package services

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// AnalyzePQBlock reads retained public payload material. A missing payload or
// unsupported profile is represented explicitly and can be retried later.
func (bs *ChainService) AnalyzePQBlock(ctx context.Context, root phase0.Root) *pqc.Block {
	return bs.AnalyzePQTransaction(ctx, root, "")
}

// AnalyzePQTransaction uses the same header and envelope for the selected
// transaction even when its index is beyond the block page display limit.
func (bs *ChainService) AnalyzePQTransaction(ctx context.Context, root phase0.Root, requested string) *pqc.Block {
	profile := ""
	if specs := bs.GetChainState().GetSpecs(); specs != nil {
		profile = specs.ConsensusProfile
	}
	b, err := bs.GetSlotDetailsByBlockroot(ctx, root)
	if err != nil || b == nil {
		return &pqc.Block{Root: fmt.Sprintf("0x%x", root[:]), Profile: profile, Error: "Retained beacon block is unavailable"}
	}
	out := pqBlockFromResponse(b, profile, requested)
	out.PayloadCanonical = "unavailable"
	rows := bs.GetDbBlocksByFilter(ctx, &dbtypes.BlockFilter{BlockRoot: root[:], WithOrphaned: 1}, 0, 1, 0)
	if len(rows) > 0 && rows[0].Block != nil {
		out.IndexedPayloadStatus = payloadStatusName(rows[0].Block.PayloadStatus)
	}
	finalized, finalizedRoot := bs.GetChainState().GetFinalizedCheckpoint()
	out.Finalized = !out.Orphaned && FinalizedByCheckpoint(out.Slot, b.Root[:], uint64(bs.GetChainState().EpochStartSlot(finalized)), finalizedRoot)
	if out.Aggregation == nil || !out.Aggregation.Supported || !out.PayloadAvailable {
		return out
	}
	out.Commitments = &pqc.Commitments{Status: "unavailable", Error: "No configured execution client supplied the complete header"}
	wires := payloadWires(b.Payload.Message.Payload)
	var bid common.Hash
	if body := b.Block.Message.Body; body != nil && body.SignedExecutionPayloadBid != nil && body.SignedExecutionPayloadBid.Message != nil {
		bid = common.Hash(body.SignedExecutionPayloadBid.Message.BlockHash)
	}
	clients := bs.GetExecutionClients()
	for i, client := range clients {
		if i >= 2 || ctx.Err() != nil {
			break
		}
		callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		raw, e := client.GetRPCClient().GetPQHeaderJSON(callCtx, common.HexToHash(out.ExecutionHash))
		if e == nil {
			canonical, canonicalErr := client.GetRPCClient().GetPQCanonicalHash(callCtx, out.ExecutionNumber)
			if canonicalErr == nil {
				out.PayloadCanonical = canonicalPayloadStatus(canonical, common.HexToHash(out.ExecutionHash))
			}
		}
		cancel()
		if e != nil {
			continue
		}
		out.Commitments = pqc.BindHeader(raw, common.HexToHash(out.ExecutionHash), bid, wires, out.Aggregation)
		out.Commitments.Source = client.GetName()
		if profile == pqc.PublicProfile {
			summaryCtx, done := context.WithTimeout(ctx, 2*time.Second)
			summary, _ := client.GetRPCClient().GetPublicAggregation(summaryCtx, common.HexToHash(out.ExecutionHash))
			done()
			out.Commitments.PublicSummary = pqc.CheckPublicSummary(summary, common.HexToHash(out.ExecutionHash), out.ExecutionNumber, out.Aggregation)
			if out.Commitments.PublicSummary == "mismatch" {
				out.Commitments.Status = "mismatch"
				out.Commitments.Error = "EL aggregation summary conflicts with the signed envelope"
			}
		}
		break
	}
	return out
}

func payloadWires(payload *all.ExecutionPayload) [][]byte {
	wires := make([][]byte, len(payload.Transactions))
	for i, raw := range payload.Transactions {
		wires[i] = raw
	}
	return wires
}

// PQBlockFromResponse keeps CL signatures and EL dependency proofs separate and
// labels parent requests separately from requests emitted by this payload.
func PQBlockFromResponse(b *CombinedBlockResponse, profile string) *pqc.Block {
	return pqBlockFromResponse(b, profile, "")
}

func pqBlockFromResponse(b *CombinedBlockResponse, profile, requested string) *pqc.Block {
	out := &pqc.Block{Profile: profile, Requests: []*pqc.Request{}, ParentRequests: []*pqc.Request{}}
	if b == nil {
		out.Error = "Beacon block is unavailable"
		return out
	}
	out.Root = fmt.Sprintf("0x%x", b.Root[:])
	out.Orphaned = b.Orphaned
	if b.Header != nil && b.Header.Message != nil {
		out.Slot = uint64(b.Header.Message.Slot)
	}
	if b.Block == nil || b.Block.Message == nil || b.Block.Message.Body == nil {
		out.Error = "Beacon block body is unavailable"
		return out
	}
	out.Slot = uint64(b.Block.Message.Slot)
	body := b.Block.Message.Body
	if profile == pqc.PublicProfile && b.Block.Version != spec.DataVersionGloas {
		out.Error = "RC3 requires a Gloas beacon block"
		return out
	}
	if b.Block.Version == spec.DataVersionPQ {
		sig, leaf := pqc.BlockSignature(profile, b.Block)
		out.Consensus = &pqc.Consensus{Proposer: uint64(b.Block.Message.ProposerIndex), SignatureBytes: uint64(len(sig)), SignatureHash: crypto.Keccak256Hash(sig).Hex(), LeafAvailable: leaf != nil, VRFLeaf: fmt.Sprintf("0x%x", body.VRFReveal[0][:]), VRFProofBytes: uint64(len(body.VRFReveal) * 32), AttestationProofBytes: uint64(len(body.AttestationProof)), AttestationProofHash: crypto.Keccak256Hash(body.AttestationProof).Hex(), Attestations: uint64(len(body.Attestations))}
		if leaf != nil {
			out.Consensus.LeafIndex = *leaf
		}
		out.ParentRequests, out.ParentRequestCount = publicPQRequests(body.ParentExecutionRequests)
	}
	if bid := body.SignedExecutionPayloadBid; bid != nil && bid.Message != nil {
		signature := bid.XMSSSignature[:]
		if pqc.IsNativeProfile(profile) {
			signature = bid.NativeXMSSSignature[:]
		} else if profile == pqc.PublicProfile {
			signature = bid.Signature[:]
		}
		out.BuilderBid = &pqc.BuilderBid{Index: uint64(bid.Message.BuilderIndex), Slot: uint64(bid.Message.Slot), ValueGwei: uint64(bid.Message.Value), ExecutionPaymentGwei: uint64(bid.Message.ExecutionPayment), GasLimit: bid.Message.GasLimit, BlockHash: common.Hash(bid.Message.BlockHash).Hex(), Signature: pqc.SummarizeSignature(signature)}
	}
	if b.Payload == nil || b.Payload.Message == nil || b.Payload.Message.Payload == nil {
		out.Error = "Execution payload envelope is unavailable; retry after it arrives"
		return out
	}
	out.EnvelopeRoot = fmt.Sprintf("0x%x", b.Payload.Message.BeaconBlockRoot[:])
	if b.Payload.Message.BeaconBlockRoot != b.Root {
		out.Error = "Execution envelope does not bind to the requested beacon root"
		return out
	}
	payload := b.Payload.Message.Payload
	signature := b.Payload.XMSSSignature[:]
	if pqc.IsNativeProfile(profile) {
		signature = b.Payload.NativeXMSSSignature[:]
	} else if profile == pqc.PublicProfile {
		if err := ValidatePublicEnvelope(b); err != nil {
			out.Error = err.Error()
			return out
		}
		signature = b.Payload.Signature[:]
	}
	out.EnvelopeSignature = pqc.SummarizeSignature(signature)
	out.PayloadAvailable = true
	out.ExecutionHash = common.Hash(payload.BlockHash).Hex()
	out.ExecutionNumber = payload.BlockNumber
	out.Aggregation = pqc.AnalyzeForTransaction(profile, payloadWires(payload), payload.DependencyProof, requested)
	out.Requests, out.RequestCount = publicPQRequests(b.Payload.Message.ExecutionRequests)
	out.RequestsLimited = out.RequestCount > uint64(len(out.Requests)) || out.ParentRequestCount > uint64(len(out.ParentRequests))
	return out
}

func publicPQRequests(r *all.ExecutionRequests) ([]*pqc.Request, uint64) {
	rows := []*pqc.Request{}
	if r == nil {
		return rows, 0
	}
	count := uint64(len(r.ValidatorPreregistrations) + len(r.BuilderPreregistrations) + len(r.VoluntaryExits) + len(r.ValidatorPQRegistrations) + len(r.BuilderPQRegistrations))
	add := func(v *pqc.Request) {
		if len(rows) < 128 {
			rows = append(rows, v)
		}
	}
	for _, v := range r.ValidatorPreregistrations {
		if v != nil {
			add(&pqc.Request{Type: "7 · Validator preregistration", Key: fmt.Sprintf("0x%x", v.PublicKey[:]), WithdrawalCredentials: fmt.Sprintf("0x%x", v.WithdrawalCredentials), VRFRoot: fmt.Sprintf("0x%x", v.VRFRoot[:])})
		}
	}
	for _, v := range r.BuilderPreregistrations {
		if v != nil {
			add(&pqc.Request{Type: "8 · Builder preregistration", Key: fmt.Sprintf("0x%x", v.PublicKey[:]), WithdrawalCredentials: fmt.Sprintf("0x%x", v.WithdrawalCredentials)})
		}
	}
	for _, v := range r.VoluntaryExits {
		if v != nil {
			add(&pqc.Request{Type: "9 · Voluntary exit request", Key: fmt.Sprintf("0x%x", v.PublicKey[:])})
		}
	}
	// Older registration schemas remain counted but are not misdecoded as current
	// preregistrations. They are retained in the original source JSON/downloads.
	return rows, count
}

func canonicalPayloadStatus(canonical, payload common.Hash) string {
	if canonical == (common.Hash{}) || payload == (common.Hash{}) {
		return "unavailable"
	}
	if canonical == payload {
		return "canonical"
	}
	return "orphaned"
}
func payloadStatusName(status dbtypes.PayloadStatus) string {
	switch status {
	case dbtypes.PayloadStatusCanonical:
		return "canonical"
	case dbtypes.PayloadStatusOrphaned:
		return "orphaned"
	default:
		return "missing"
	}
}

// ValidatePublicEnvelope binds downloads and analysis to the same Gloas bid.
func ValidatePublicEnvelope(b *CombinedBlockResponse) error {
	if b == nil || b.Block == nil || b.Block.Version != spec.DataVersionGloas || b.Block.Message == nil || b.Block.Message.Body == nil || b.Payload == nil || b.Payload.Version != spec.DataVersionGloas || b.Payload.Message == nil || b.Payload.Message.Payload == nil {
		return fmt.Errorf("missing RC3 Gloas block or envelope")
	}
	block, env := b.Block.Message, b.Payload.Message
	bid := block.Body.SignedExecutionPayloadBid
	if env.BeaconBlockRoot != b.Root || env.ParentBeaconBlockRoot != block.ParentRoot ||
		env.Payload.DependencyProof == nil || env.Payload.SlotNumber != uint64(block.Slot) ||
		bid == nil || bid.Message == nil || bid.Message.Slot != block.Slot ||
		bid.Message.BuilderIndex != env.BuilderIndex || bid.Message.BlockHash != env.Payload.BlockHash ||
		bid.Message.ParentBlockRoot != block.ParentRoot || bid.Message.ParentBlockHash != env.Payload.ParentHash ||
		bid.Message.PrevRandao != env.Payload.PrevRandao || bid.Message.GasLimit != env.Payload.GasLimit {
		return fmt.Errorf("RC3 envelope, slot, parent or bid does not match the selected beacon block")
	}
	// Gloas execution requests are progressive lists. Hash the original
	// requests before the presentation layer reduces them to visible rows.
	if env.ExecutionRequests == nil || env.ExecutionRequests.Version != spec.DataVersionGloas {
		return fmt.Errorf("missing Gloas execution requests")
	}
	root, err := env.ExecutionRequests.HashTreeRoot()
	if err != nil || root != bid.Message.ExecutionRequestsRoot {
		return fmt.Errorf("execution requests do not match the RC3 bid")
	}
	return nil
}
