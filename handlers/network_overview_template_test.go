package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
	"testing"

	"github.com/ethpandaops/dora/templates"
	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
)

func TestNetworkOverviewFirstPaintUsesConfiguredEpochLength(t *testing.T) {
	old := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = old }()
	raw, err := templates.Files.ReadFile("index/networkOverview.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("overview").Funcs(utils.GetTemplateFuncs()).Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, slots := range []uint64{8, 32, 64} {
		t.Run(fmt.Sprint(slots), func(t *testing.T) {
			data := &models.IndexPageData{SlotsPerEpoch: slots, CurrentScheduledCount: 5, CurrentEpoch: 12, CurrentEpochProgress: 37.5}
			var html bytes.Buffer
			if err := view.ExecuteTemplate(&html, "networkOverview", data); err != nil {
				t.Fatal(err)
			}
			output := html.String()
			if !strings.Contains(output, fmt.Sprintf("5 / %d slots left in epoch 12", slots)) {
				t.Fatal("initial HTML does not reflect the chain's configured epoch length")
			}
			if !strings.Contains(output, `aria-valuemax="100"`) || strings.Contains(output, `:aria-valuenow=`) {
				t.Fatal("progress accessibility attributes are not valid percentage values")
			}
		})
	}
}
