package handlers

import (
	"bytes"
	"context"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"html/template"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/templates"
	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
)

func TestPQCursorRejectsMalformedOrUnboundedInput(t *testing.T) {
	for _, v := range []string{"-1", "0", "2147483648", "1e3", "<script>", " 10"} {
		if _, e := parsePQBefore(v); e == nil {
			t.Errorf("accepted %q", v)
		}
	}
	for _, v := range []string{"", "1", "2147483647"} {
		if _, e := parsePQBefore(v); e != nil {
			t.Errorf("rejected %q", v)
		}
	}
}

func TestPQPageCountsUnavailableSeparatelyFromInlineAndAggregation(t *testing.T) {
	d := &models.PQCPageData{}
	for _, b := range []*pqc.Block{nil, {}, {PayloadAvailable: true, PayloadCanonical: "canonical", Aggregation: &pqc.Aggregation{Status: "proof_unavailable"}}, {PayloadAvailable: true, PayloadCanonical: "canonical", Aggregation: &pqc.Aggregation{Status: "inline", PQTransactionCount: 3}}, {PayloadAvailable: true, PayloadCanonical: "canonical", Aggregation: &pqc.Aggregation{Status: "aggregate", PQTransactionCount: 3, ClaimCount: 3, ProofBytes: 159920}}} {
		addPQCounts(d, b)
	}
	if d.UnavailableBlocks != 3 || d.AggregateBlocks != 1 || d.InlineBlocks != 1 || d.ProofBytes != 159920 || d.PQTransactions != 6 || d.Claims != 3 {
		t.Fatalf("incorrect material inventory: %+v", d)
	}
}

func TestPQTemplatesExposeProvenanceWithoutClaimingCryptographicVerification(t *testing.T) {
	old := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = old }()
	b := &pqc.Block{Slot: 123, Root: "0x123", Profile: pqc.PrivateProfile, Finalized: true, PayloadAvailable: true, PayloadCanonical: "canonical", Aggregation: &pqc.Aggregation{Status: "aggregate", ProofBytes: 159920, DeclaredSignatureBytes: 23220, ClaimCount: 3, Transactions: []*pqc.Transaction{{Hash: "0x123", Index: 4, Declarations: []*pqc.Declaration{{Scheme: "SPHINCS+", Key: "<script>bad()</script>", Witness: "aggregate", UsesSignatureHash: true, SignatureBytes: 7740}}}}}, Commitments: &pqc.Commitments{Status: "match", Source: "test EL"}, Consensus: &pqc.Consensus{SignatureBytes: 2404, LeafIndex: 99, AttestationProofBytes: 32000}, Requests: []*pqc.Request{{Type: "7 · Validator preregistration", Key: "0xabc"}}}
	for _, tc := range []struct {
		file string
		data any
		want []string
	}{{"pqc/block.html", b, []string{string(utils.FormatAddCommas(159920)), string(utils.FormatAddCommas(23220)), "Dora does not cryptographically verify", "leaf index", "Current payload", "/pqc/tx/4", "not evidence of a completed eligible exit"}}, {"pqc/overview.html", &models.PQCPageData{Supported: true, Profile: pqc.PrivateProfile, SDKRevision: pqc.SDKRevision, Blocks: []*pqc.Block{b}}, []string{"This page", "EIP-8025", "not prover process counters", string(utils.FormatAddCommas(159920))}}} {
		raw, e := templates.Files.ReadFile(tc.file)
		if e != nil {
			t.Fatal(e)
		}
		tmpl, e := template.New("test").Funcs(utils.GetTemplateFuncs()).Parse(string(raw))
		if e != nil {
			t.Fatal(e)
		}
		if tc.file == "pqc/block.html" {
			partial, err := templates.Files.ReadFile("pqc/native_ptc.html")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = tmpl.Parse(string(partial)); err != nil {
				t.Fatal(err)
			}
		}
		var out bytes.Buffer
		if e = tmpl.ExecuteTemplate(&out, "page", tc.data); e != nil {
			t.Fatal(e)
		}
		html := out.String()
		for _, want := range tc.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s misses %q", tc.file, want)
			}
		}
		if strings.Contains(html, "<script>bad()") {
			t.Fatal("public key not escaped")
		}
	}
	b.Aggregation = nil
	b.Commitments = nil
	b.PayloadAvailable = false
	b.Error = "Payload unavailable"
	raw, _ := templates.Files.ReadFile("pqc/block.html")
	tmpl, e := template.New("missing").Funcs(utils.GetTemplateFuncs()).Parse(string(raw))
	if e != nil {
		t.Fatal(e)
	}
	partial, err := templates.Files.ReadFile("pqc/native_ptc.html")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tmpl.Parse(string(partial)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if e = tmpl.ExecuteTemplate(&out, "page", b); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out.String(), "not an invalid consensus verdict") || strings.Contains(out.String(), "Hash bindings: match") {
		t.Fatal("missing payload rendered as success")
	}
}

func TestPQInventoryBoundsConcurrencyPreservesOrderAndHonorsCancellation(t *testing.T) {
	roots := make([]phase0.Root, 40)
	for i := range roots {
		roots[i][0] = byte(i)
	}
	var active atomic.Int32
	blocks, complete := collectPQBlocks(context.Background(), roots, func(ctx context.Context, root phase0.Root) *pqc.Block {
		n := active.Add(1)
		defer active.Add(-1)
		if n > 4 {
			t.Errorf("unbounded reads: %d", n)
		}
		time.Sleep(time.Millisecond)
		return &pqc.Block{Slot: uint64(root[0])}
	})
	if !complete || len(blocks) != 40 {
		t.Fatal("incomplete inventory")
	}
	for i, b := range blocks {
		if b == nil || b.Slot != uint64(i) {
			t.Fatal("cursor ordering changed")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	canceled, complete := collectPQBlocks(ctx, roots, func(context.Context, phase0.Root) *pqc.Block { calls++; return &pqc.Block{} })
	if complete || calls != 0 || len(canceled) != 40 {
		t.Fatal("cancellation ignored")
	}
}

func TestPQTransactionSelectionUsesExactSparseUIDAndCanonicalReceiptMapping(t *testing.T) {
	hash := common.HexToHash("0x01")
	other := common.HexToHash("0x02")
	canonical := &dbtypes.Slot{BlockUid: 12<<16 | 9, Slot: 12, Status: dbtypes.Canonical, PayloadStatus: dbtypes.PayloadStatusOrphaned, EthBlockHash: hash[:]}
	losing := &dbtypes.Slot{BlockUid: 12<<16 | 3, Slot: 12, Status: dbtypes.Canonical, PayloadStatus: dbtypes.PayloadStatusCanonical, EthBlockHash: other[:]}
	blocks := []*dbtypes.Slot{losing, canonical}
	if transactionInclusionBlock(canonical.BlockUid, blocks) != canonical || transactionInclusionBlock(losing.BlockUid, blocks) != losing || transactionInclusionBlock(12<<16|5, blocks) != nil {
		t.Fatal("slice order substituted a different inclusion root")
	}
	if !transactionInclusionCanonical(canonical, hash) || transactionInclusionCanonical(losing, hash) {
		t.Fatal("stale payload metadata overrode the current canonical receipt mapping")
	}
	orphan := *canonical
	orphan.Status = dbtypes.Orphaned
	if transactionInclusionCanonical(&orphan, hash) {
		t.Fatal("canonical EL hash made an orphan beacon inclusion canonical")
	}
	if transactionInclusionCanonical(canonical, common.Hash{}) {
		t.Fatal("missing oracle silently corrected orphan metadata")
	}
}

func TestRC3SummaryGatesCounters(t *testing.T) {
	page := &models.PQCPageData{}
	b := &pqc.Block{Profile: pqc.PublicProfile, PayloadAvailable: true, PayloadCanonical: "canonical", Aggregation: &pqc.Aggregation{Status: "aggregate", ClaimCount: 16, ProofBytes: 200}}
	addPQCounts(page, b)
	b.Commitments = &pqc.Commitments{Status: "match", PublicSummary: "mismatch"}
	addPQCounts(page, b)
	b.Commitments.PublicSummary = "unavailable"
	addPQCounts(page, b)
	if page.UnavailableBlocks != 2 || page.AggregateBlocks != 1 || page.ProofBytes != 200 || page.Claims != 16 {
		t.Fatalf("unexpected counters %+v", page)
	}
}
