package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/services"
	"github.com/ethpandaops/dora/templates"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/gorilla/mux"
)

const pqPageSize = 100

func getPQBlock(root phase0.Root) (*pqc.Block, error) {
	res, err := services.GlobalFrontendCache.ProcessCachedPage(fmt.Sprintf("pqblock:v3:%x", root[:]), true, &models.PQBlockResponse{}, func(call *services.FrontendCacheProcessingPage) any {
		call.CacheTimeout = 15 * time.Second
		block := services.GlobalBeaconService.AnalyzePQBlock(call.CallCtx, root)
		if block.Error == "" && block.Consensus != nil && block.Consensus.SignatureBytes == 1556 && pqc.IsNativeProfile(block.Profile) {
			view, err := services.GlobalBeaconService.GetNativePTCView(call.CallCtx, root, phase0.Slot(block.Slot), 0, false)
			if err != nil {
				view = &pqc.NativePTCView{Native: true, Slot: block.Slot, BlockRoot: block.Root, Status: "unavailable", Note: "Retained native PTC observations unavailable; no non-voter conclusion is made."}
			}
			block.NativePTC = view
		}
		return &models.PQBlockResponse{Block: block}
	})
	if err != nil {
		return nil, err
	}
	data, ok := res.(*models.PQBlockResponse)
	if !ok || data.Block == nil {
		return nil, ErrInvalidPageModel
	}
	return data.Block, nil
}

// PQC shows a bounded, cursor-paginated inventory of indexed canonical nonempty
// payloads. Its counters describe exactly the displayed page, never all history.
func PQC(w http.ResponseWriter, r *http.Request) {
	if err := services.GlobalCallRateLimiter.CheckCallLimit(r, 2); err != nil {
		handlePageError(w, r, err)
		return
	}
	before, err := parsePQBefore(r.URL.Query().Get("before"))
	if err != nil {
		http.Error(w, "Invalid before cursor", http.StatusBadRequest)
		return
	}
	key := fmt.Sprintf("pqoverview:v3:%d", before)
	res, err := services.GlobalFrontendCache.ProcessCachedPage(key, true, &models.PQCPageData{}, func(call *services.FrontendCacheProcessingPage) any {
		call.CacheTimeout = 15 * time.Second
		return buildPQCPage(call.CallCtx, before)
	})
	if err != nil {
		handlePageError(w, r, err)
		return
	}
	files := append(layoutTemplateFiles, "pqc/overview.html")
	data := InitPageData(w, r, "blockchain", "/pqc", "PQC / EIP-8288", files)
	data.Data = res
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	handleTemplateError(w, r, "pqc.go", "PQC", "", templates.GetTemplate(files...).ExecuteTemplate(w, "layout", data))
}

func parsePQBefore(raw string) (uint64, error) {
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.ParseUint(raw, 10, 31)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("invalid cursor")
	}
	return n, nil
}

func buildPQCPage(ctx context.Context, before uint64) *models.PQCPageData {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	data := &models.PQCPageData{Before: before, SDKRevision: pqc.SDKRevision, Blocks: []*pqc.Block{}}
	if specs := services.GlobalBeaconService.GetChainState().GetSpecs(); specs != nil {
		data.Profile = specs.ConsensusProfile
	}
	data.Native = pqc.IsNativeProfile(data.Profile)
	data.SDKRevision = pqc.SDKForProfile(data.Profile)
	data.Supported = pqc.IsSupportedProfile(data.Profile)
	if data.Supported {
		data.Service = pqc.ReadServiceStatus(ctx, utils.Config.PQC.AggregatorURL, utils.Config.PQC.TokenFile, utils.Config.PQC.WorkerSHA256, data.Profile)
	}
	if !data.Supported {
		return data
	}
	one := uint64(1)
	filter := &dbtypes.BlockFilter{MinTxCount: &one, WithOrphaned: 0, WithMissing: 0}
	if before > 0 {
		max := before - 1
		filter.MaxSlot = &max
	}
	rows := services.GlobalBeaconService.GetDbBlocksByFilter(ctx, filter, 0, pqPageSize+1, 0)
	data.HasMore = len(rows) > pqPageSize
	if data.HasMore {
		rows = rows[:pqPageSize]
	}
	roots := make([]phase0.Root, 0, len(rows))
	for _, row := range rows {
		if row.Block == nil || len(row.Block.Root) != 32 {
			data.Incomplete = true
			continue
		}
		roots = append(roots, phase0.Root(row.Block.Root))
		data.NextBefore = row.Block.Slot
	}
	blocks, complete := collectPQBlocks(ctx, roots, services.GlobalBeaconService.AnalyzePQBlock)
	data.Incomplete = data.Incomplete || !complete
	seen := map[string]bool{}
	for i, block := range blocks {
		if block == nil {
			block = &pqc.Block{Root: fmt.Sprintf("0x%x", roots[i][:]), Profile: data.Profile, Error: "Explorer query timed out; refresh to retry"}
		}
		data.Blocks = append(data.Blocks, block)
		if block.PayloadCanonical == "canonical" && seen[block.ExecutionHash] {
			data.RepeatedPayloads++
		} else {
			addPQCounts(data, block)
			if block.PayloadCanonical == "canonical" {
				seen[block.ExecutionHash] = true
			}
		}
	}
	return data
}

// collectPQBlocks bounds simultaneous retained payload/header reads and keeps
// the database cursor order stable even when clients respond out of order.
func collectPQBlocks(ctx context.Context, roots []phase0.Root, analyze func(context.Context, phase0.Root) *pqc.Block) ([]*pqc.Block, bool) {
	blocks := make([]*pqc.Block, len(roots))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() == nil {
					blocks[i] = analyze(ctx, roots[i])
				}
			}
		}()
	}
	for i := range roots {
		select {
		case jobs <- i:
		case <-ctx.Done():
		}
	}
	close(jobs)
	wg.Wait()
	return blocks, ctx.Err() == nil
}

func addPQCounts(data *models.PQCPageData, b *pqc.Block) {
	if b != nil && b.PayloadCanonical == "orphaned" {
		data.OrphanedPayloads++
		return
	}
	if b == nil || !b.PayloadAvailable || b.Aggregation == nil || b.PayloadCanonical != "canonical" {
		data.UnavailableBlocks++
		return
	}
	a := b.Aggregation
	if b.Profile == pqc.PublicProfile && (b.Commitments == nil || b.Commitments.Status != "match" || b.Commitments.PublicSummary == "mismatch") {
		data.UnavailableBlocks++
		return
	}
	switch a.Status {
	case "aggregate":
		data.AggregateBlocks++
	case "inline":
		data.InlineBlocks++
	case "unsupported", "proof_unavailable", "inconsistent":
		data.UnavailableBlocks++
	}
	data.Claims += a.ClaimCount
	data.PQTransactions += a.PQTransactionCount
	data.ProofBytes += a.ProofBytes
}

// SlotPQC is the dedicated signature-aggregation page; EIP-8025 execution proofs
// retain their original independent tab and verification path.
func SlotPQC(w http.ResponseWriter, r *http.Request) {
	if err := services.GlobalCallRateLimiter.CheckCallLimit(r, 1); err != nil {
		handlePageError(w, r, err)
		return
	}
	_, root, ok := resolveSlotPathBlock(r.Context(), mux.Vars(r)["slotOrHash"])
	if !ok {
		http.Error(w, "Indexed block not found", http.StatusNotFound)
		return
	}
	b, err := getPQBlock(root)
	if err != nil {
		handlePageError(w, r, err)
		return
	}
	if r.URL.Query().Get("format") == "json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(b)
		return
	}
	files := append(layoutTemplateFiles, "pqc/block.html", "pqc/native_ptc.html")
	data := InitPageData(w, r, "blockchain", fmt.Sprintf("/slot/%s/pqc", b.Root), "PQC block", files)
	data.Data = b
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	handleTemplateError(w, r, "pqc.go", "SlotPQC", "", templates.GetTemplate(files...).ExecuteTemplate(w, "layout", data))
}

// SlotPQDownload serves only already indexed public wire. A stripped transaction
// download stays stripped; no unavailable original signatures are synthesized.
func SlotPQDownload(w http.ResponseWriter, r *http.Request) {
	if err := services.GlobalCallRateLimiter.CheckCallLimit(r, 2); err != nil {
		handlePageError(w, r, err)
		return
	}
	_, root, ok := resolveSlotPathBlock(r.Context(), mux.Vars(r)["slotOrHash"])
	if !ok {
		http.Error(w, "Indexed block not found", http.StatusNotFound)
		return
	}
	specs := services.GlobalBeaconService.GetChainState().GetSpecs()
	if specs == nil || !pqc.IsSupportedProfile(specs.ConsensusProfile) {
		http.Error(w, "Unsupported explorer profile", http.StatusNotFound)
		return
	}
	b, e := services.GlobalBeaconService.GetSlotDetailsByBlockroot(r.Context(), root)
	if e != nil || b == nil || b.Payload == nil || b.Payload.Message == nil || b.Payload.Message.Payload == nil {
		http.Error(w, "Payload unavailable", http.StatusNotFound)
		return
	}
	if b.Payload.Message.BeaconBlockRoot != root || (specs.ConsensusProfile == pqc.PublicProfile && services.ValidatePublicEnvelope(b) != nil) {
		http.Error(w, "Envelope beacon-root binding mismatch", http.StatusConflict)
		return
	}
	payload := b.Payload.Message.Payload
	var raw []byte
	name := "dependency-proof"
	if mux.Vars(r)["kind"] == "proof" {
		if specs.ConsensusProfile == pqc.PublicProfile {
			evidence, err := getPQBlock(root)
			if err != nil || evidence == nil || evidence.Commitments == nil || evidence.Commitments.Status != "match" || evidence.Commitments.PublicSummary == "mismatch" || evidence.Commitments.ProofHash != crypto.Keccak256Hash(payload.DependencyProof).Hex() {
				http.Error(w, "Unbound public proof", http.StatusConflict)
				return
			}
		}
		raw = payload.DependencyProof
		if len(raw) == 0 || len(raw) > pqc.MaxProofBytes {
			http.Error(w, "Dependency proof unavailable", http.StatusNotFound)
			return
		}
	} else {
		index, e := strconv.ParseUint(mux.Vars(r)["index"], 10, 32)
		if e != nil || index >= uint64(len(payload.Transactions)) {
			http.Error(w, "Transaction not found", http.StatusNotFound)
			return
		}
		raw = payload.Transactions[index]
		name = fmt.Sprintf("transaction-%d", index)
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"pq-%x-%s.bin\"", root[:], name))
	w.Header().Set("ETag", fmt.Sprintf("\"%s\"", crypto.Keccak256Hash(raw).Hex()))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(raw)
}

// attachTransactionPQ selects the exact displayed inclusion root, including an
// explicitly selected orphan. It never substitutes another block's proof.
func attachTransactionPQ(ctx context.Context, page *models.TransactionPageData) {
	specs := services.GlobalBeaconService.GetChainState().GetSpecs()
	if specs == nil || !pqc.IsSupportedProfile(specs.ConsensusProfile) || len(page.BlockRoot) != 32 {
		return
	}
	expected := fmt.Sprintf("0x%x", page.TxHash)
	b := services.GlobalBeaconService.AnalyzePQTransaction(ctx, phase0.Root(page.BlockRoot), expected)
	if b.Aggregation == nil {
		return
	}
	page.PQPayloadCanonical = b.PayloadCanonical
	page.PQBlockStatus = b.Aggregation.Status
	if b.Commitments != nil {
		page.PQCommitmentStatus = b.Commitments.Status
	}
	for _, tx := range b.Aggregation.Transactions {
		if tx.Hash == expected && len(tx.Declarations) > 0 {
			page.PQ = tx
			return
		}
	}
}
