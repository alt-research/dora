package templates

import (
	"bytes"
	"html/template"
	"testing"

	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/types/models"
	"github.com/stretchr/testify/require"
)

func TestPublic8288Pages(t *testing.T) {
	render := func(value any, files ...string) string {
		t.Helper()
		tmpl, err := template.New("page").Funcs(template.FuncMap(templateFuncs)).ParseFS(Files, files...)
		require.NoError(t, err)
		var buf bytes.Buffer
		require.NoError(t, tmpl.ExecuteTemplate(&buf, "page", value))
		return buf.String()
	}
	agg := &pqc.Aggregation{Profile: pqc.PublicProfile, Supported: true, Status: "aggregate", Guest: pqc.PublicGuest, DependencyCount: 2, ClaimCount: 1, ProofBytes: 10000, AggregateReferenceBytes: 5646, ProofDeltaBytes: -4354}
	block := &pqc.Block{Profile: pqc.PublicProfile, Root: "0xabcdef", Aggregation: agg, Commitments: &pqc.Commitments{Status: "match", PublicSummary: "match"}, PayloadAvailable: true, PayloadCanonical: "canonical"}
	detail := func() string { return render(block, "pqc/block.html", "pqc/native_ptc.html") }
	s := detail()
	for _, want := range []string{"Public RC3", "-4354 bytes", "proof overhead", "2 Mode 5", "/slot/0xabcdef/pqc/proof", pqc.PublicGuest} {
		require.Contains(t, s, want)
	}
	require.NotContains(t, s, "Post-quantum consensus")
	block.Commitments.PublicSummary = "mismatch"
	require.NotContains(t, detail(), "/pqc/proof")
	block.Commitments = nil
	require.NotContains(t, detail(), "/pqc/proof")
	overview := render(&models.PQCPageData{Profile: pqc.PublicProfile, Supported: true, Blocks: []*pqc.Block{block}}, "pqc/overview.html")
	require.Contains(t, overview, "Gloas")
	require.NotContains(t, overview, "XMSS proposer")
}
