package handlers

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/ethpandaops/dora/templates"
	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
)

func TestNativeOverviewDistinguishesMode5FromInlineProofAndHistoricalFormats(t *testing.T) {
	previous := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = previous }()
	raw, err := templates.Files.ReadFile("pqc/overview.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("test").Funcs(utils.GetTemplateFuncs()).Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = view.ExecuteTemplate(&out, "page", &models.PQCPageData{Supported: true, Profile: "eip8288-7188434f-pq780d3d1f-il-v1"}); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Native mode5 frames declare aggregate dependencies", "mode3 PROOF frames retain inline witnesses", "Earlier private profiles", "It does not run the signature verifier"} {
		if !strings.Contains(out.String(), text) {
			t.Errorf("missing distinction %q", text)
		}
	}
	if strings.Contains(out.String(), "Private mode-3 PROOF frames declare key/message claims") {
		t.Fatal("native page still describes the old aggregation declaration")
	}
}
