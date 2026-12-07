package models

import (
	"encoding/json"
	"testing"
)

func TestSlotAndBlockJSONSeparateFinalizedFromScheduled(t *testing.T) {
	for _, row := range []any{SlotsPageDataSlot{Finalized: true}, BlocksPageDataSlot{Finalized: true}} {
		raw, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		var object map[string]any
		if err := json.Unmarshal(raw, &object); err != nil {
			t.Fatal(err)
		}
		if object["finalized"] != true || object["scheduled"] != false {
			t.Fatal("finalized/scheduled meanings were interchanged", string(raw))
		}
	}
}
