package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/sirupsen/logrus"
)

func TestNativePTCCommitteeUsesExactNativeStateAndPreservesRepeatedSeats(t *testing.T) {
	for _, fault := range []string{"", "wrong-root", "wrong-slot", "old-signature", "optimistic-header", "optimistic-committee", "committee-slot", "committee-size", "bad-index", "missing-header"} {
		t.Run(fault, func(t *testing.T) {
			message := &phase0.BeaconBlockHeader{Slot: 42, StateRoot: phase0.Root{0x12}}
			calculated, err := message.HashTreeRoot()
			if err != nil {
				t.Fatal(err)
			}
			root := phase0.Root(calculated)
			rootText := fmt.Sprintf("0x%x", root[:])
			messageForResponse := *message
			if fault == "wrong-slot" {
				messageForResponse.Slot++
			}
			if fault == "wrong-root" {
				rootText = fmt.Sprintf("0x%x", phase0.Root{0x99})
			}
			signature := "0x" + strings.Repeat("ab", 1556)
			if fault == "old-signature" {
				signature = "0x" + strings.Repeat("ab", 96)
			}
			members := []string{"1", "1", "3", "3", "1", "3", "1", "3"}
			if fault == "committee-size" {
				members = members[:7]
			}
			if fault == "bad-index" {
				members[0] = "-1"
			}
			slot := "42"
			if fault == "committee-slot" {
				slot = "43"
			}
			var calls atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				switch r.URL.Path {
				case fmt.Sprintf("/eth/v1/beacon/headers/0x%x", root[:]):
					if fault == "missing-header" {
						http.NotFound(w, r)
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"execution_optimistic": fault == "optimistic-header", "data": map[string]any{"root": rootText, "canonical": false, "header": map[string]any{"message": &messageForResponse, "signature": signature}}})
				case fmt.Sprintf("/eth/v1/beacon/states/0x%x/ptc", message.StateRoot[:]):
					if r.URL.Query().Get("slot") != "42" {
						t.Error("lost explicit slot")
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"execution_optimistic": fault == "optimistic-committee", "data": map[string]any{"slot": slot, "validators": members}})
				default:
					t.Errorf("used another branch or head fallback: %s", r.URL)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client := &BeaconClient{endpoint: server.URL, logger: logrus.New()}
			actual, err := client.GetNativePTCCommittee(context.Background(), root, 42, 8)
			if fault != "" {
				if err == nil || actual != nil {
					t.Fatalf("accepted %s: %v", fault, actual)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(actual, []phase0.ValidatorIndex{1, 1, 3, 3, 1, 3, 1, 3}) || calls.Load() != 2 {
				t.Fatalf("exact orphan membership changed: %v %v calls=%d", actual, err, calls.Load())
			}
		})
	}
}
