package handlers

import (
	"bytes"
	"encoding/json"
	"html/template"
	"strings"
	"testing"

	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/templates"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
	dynssz "github.com/pk910/dynamic-ssz"
)

func TestNativePTCDisplayAndCacheRetainUnknownMembershipAndZeroLeaf(t *testing.T) {
	leaf := uint64(0)
	view := &pqc.NativePTCView{Native: true, Slot: 42, BlockRoot: "0x1234", Status: "observed", CommitteeSize: 8, Note: "Missing observations do not establish non-voters.", Observations: []*pqc.NativePTCObservation{{ValidatorIndex: 9, Observer: "<script>observer</script>", Authentication: &pqc.SignatureSummary{Family: "leanXMSS SDK0.22", Bytes: 1556, Leaf: &leaf}, Membership: "unavailable", SignedJSON: json.RawMessage(`{"original":"retained"}`)}}}
	raw, err := templates.Files.ReadFile("pqc/native_ptc.html")
	if err != nil {
		t.Fatal(err)
	}
	tmpl, err := template.New("test").Funcs(utils.GetTemplateFuncs()).Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = tmpl.ExecuteTemplate(&out, "native_ptc", view); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"slot 42", "1556 bytes", "Carried leaf 0", "Exact membership unavailable", "Missing observations", "/api/v1/slot/0x1234/ptc_votes"} {
		if !strings.Contains(out.String(), text) {
			t.Errorf("native PTC view misses %q", text)
		}
	}
	if strings.Contains(out.String(), "<script>observer") {
		t.Fatal("observer name was not escaped")
	}
	page := &models.PQBlockResponse{Block: &pqc.Block{Slot: 42, NativePTC: view}}
	codec := dynssz.NewDynSsz(map[string]any{}, dynssz.WithExtendedTypes())
	encoded, err := codec.MarshalSSZ(page)
	if err != nil {
		t.Fatal(err)
	}
	var restored models.PQBlockResponse
	if err = codec.UnmarshalSSZ(&restored, encoded); err != nil {
		t.Fatal(err)
	}
	if restored.Block.NativePTC == nil || restored.Block.NativePTC.Slot != 42 || len(restored.Block.NativePTC.Observations) != 1 || *restored.Block.NativePTC.Observations[0].Authentication.Leaf != 0 || !bytes.Equal(restored.Block.NativePTC.Observations[0].SignedJSON, view.Observations[0].SignedJSON) {
		t.Fatal("native PTC frontend cache lost facts or original bytes")
	}
}
