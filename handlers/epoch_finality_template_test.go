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

func TestIndexedVotesCannotContradictConsensusFinality(t *testing.T) {
	old := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = old }()
	raw, err := templates.Files.ReadFile("epoch/epoch.html")
	if err != nil {
		t.Fatal(err)
	}
	shared, err := templates.Files.ReadFile("_shared/arrival_chart.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("epoch").Funcs(utils.GetTemplateFuncs()).Parse(string(raw) + string(shared))
	if err != nil {
		t.Fatal(err)
	}
	for _, finalized := range []bool{true, false} {
		var out bytes.Buffer
		data := &models.EpochPageData{Epoch: 0, Finalized: finalized, TargetVoteParticipation: 37.5, FinalityThreshold: 200.0 / 3}
		if err := view.ExecuteTemplate(&out, "page", data); err != nil {
			t.Fatal(err)
		}
		text := out.String()
		if strings.Contains(text, "cannot be justified") {
			t.Fatal("an incomplete display index was used as a consensus verdict")
		}
		if finalized && !strings.Contains(text, "Consensus has finalized this epoch") {
			t.Fatal("finalized checkpoint was contradicted")
		}
		if !finalized && !strings.Contains(text, "alone do not determine consensus justification") {
			t.Fatal("unfinalized display makes an unsupported verdict")
		}
	}
}
