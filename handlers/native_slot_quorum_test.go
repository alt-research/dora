package handlers

import (
	"bytes"
	"encoding/json"
	"html/template"
	"strings"
	"testing"

	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/templates"
	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
)

func TestNativeSlotDoesNotReportDefaultLegacyPaymentColumnsAsFailedQuorum(t *testing.T) {
	old := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = old }()
	raw, err := templates.Files.ReadFile("slot/overview.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("overview").Funcs(utils.GetTemplateFuncs()).Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, native := range []bool{false, true} {
		block := &models.SlotPageBlockData{SlotsPerEpoch: 8, BuilderPayment: &models.SlotPageBuilderPayment{Quorum: 60}}
		if native {
			applyNativePTCView(block, &pqc.NativePTCView{Native: true, Status: "observed", CommitteeSize: 8})
			if block.BuilderPayment != nil {
				t.Fatal("unindexed native payment escaped into JSON")
			}
			encoded, err := json.Marshal(block)
			if err != nil || !bytes.Contains(encoded, []byte(`"builder_payment":null`)) {
				t.Fatalf("native API fabricated payment data: %s %v", encoded, err)
			}
		}
		var output bytes.Buffer
		if err := view.ExecuteTemplate(&output, "block_overview", &models.SlotPageData{Slot: 598, Status: 1, Block: block}); err != nil {
			t.Fatal(err)
		}
		text := output.String()
		if !strings.Contains(text, "An epoch contains 8 slots") {
			t.Fatal("epoch tooltip ignores the actual preset")
		}
		if native {
			if strings.Contains(text, "Below quorum") || strings.Contains(text, "Payload Vote Quorum:") || !strings.Contains(text, "Payment quorum is not indexed for this native profile") {
				t.Fatal("native observations became an invented settlement verdict")
			}
		} else if !strings.Contains(text, "Below quorum") {
			t.Fatal("legacy payment display was lost")
		}
	}
	var missed bytes.Buffer
	if err := view.ExecuteTemplate(&missed, "block_overview", &models.SlotPageData{Slot: 599}); err != nil {
		t.Fatal("missed-slot overview requires no block", err)
	}
	if !strings.Contains(missed.String(), "Epoch number for the configured consensus preset") {
		t.Fatal("missing-slot epoch tooltip invents a preset")
	}
}
