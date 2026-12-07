package rpc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/sirupsen/logrus"
)

func TestPQHeaderRPCUsesExactHashAndPreservesPrivateFields(t *testing.T) {
	hash := common.HexToHash("0x123")
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
			t.Error(e)
			return
		}
		if req.Method != "eth_getBlockByHash" || len(req.Params) != 2 || string(req.Params[0]) != `"`+hash.Hex()+`"` || string(req.Params[1]) != "false" {
			t.Errorf("unsafe header lookup: %+v", req)
		}
		calls++
		w.Header().Set("Content-Type", "application/json")
		result := json.RawMessage(`{"dependencyProofHash":"0xabc","blockDepsHash":"0xdef"}`)
		if calls > 1 {
			result = json.RawMessage(`null`)
		}
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer server.Close()
	client, e := NewExecutionClient("test", server.URL, nil, nil, logrus.New())
	if e != nil {
		t.Fatal(e)
	}
	if e = client.Initialize(context.Background()); e != nil {
		t.Fatal(e)
	}
	raw, e := client.GetPQHeaderJSON(context.Background(), hash)
	if e != nil {
		t.Fatal(e)
	}
	var fields map[string]string
	if e = json.Unmarshal(raw, &fields); e != nil || fields["blockDepsHash"] != "0xdef" || fields["dependencyProofHash"] != "0xabc" {
		t.Fatalf("private fields lost: %s / %v", raw, e)
	}
	if _, e = client.GetPQHeaderJSON(context.Background(), hash); e == nil {
		t.Fatal("null header accepted")
	}
	if _, e = (&ExecutionClient{}).GetPQHeaderJSON(context.Background(), hash); e == nil {
		t.Fatal("uninitialized client accepted")
	}
}

func TestPQCanonicalMappingUsesNumberAndRejectsUnknownOrWrongNumber(t *testing.T) {
	hash := common.HexToHash("0x123")
	mode := "good"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Method != "eth_getBlockByNumber" || len(req.Params) != 2 || string(req.Params[0]) != `"0x13a"` || string(req.Params[1]) != "false" {
			t.Errorf("unsafe canonical lookup: %+v", req)
		}
		var result any = map[string]any{"hash": hash.Hex(), "number": "0x13a"}
		if mode == "unknown" {
			result = nil
		}
		if mode == "wrong-number" {
			result = map[string]any{"hash": hash.Hex(), "number": "0x13b"}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer server.Close()
	client, e := NewExecutionClient("test", server.URL, nil, nil, logrus.New())
	if e != nil {
		t.Fatal(e)
	}
	if e = client.Initialize(context.Background()); e != nil {
		t.Fatal(e)
	}
	got, e := client.GetPQCanonicalHash(context.Background(), 314)
	if e != nil || got != hash {
		t.Fatalf("canonical hash: %s %v", got, e)
	}
	for _, bad := range []string{"unknown", "wrong-number"} {
		mode = bad
		if _, e = client.GetPQCanonicalHash(context.Background(), 314); e == nil {
			t.Fatalf("%s mapping accepted", bad)
		}
	}
}

func TestPQTransactionInclusionRejectsMismatchedReceiptAndReorg(t *testing.T) {
	tx := common.HexToHash("0x01")
	block := common.HexToHash("0x02")
	other := common.HexToHash("0x03")
	mode := "good"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		var result any
		if req.Method == "eth_getTransactionReceipt" {
			result = map[string]any{"transactionHash": tx.Hex(), "blockHash": block.Hex(), "blockNumber": "0xa"}
			if mode == "wrong-tx" {
				result = map[string]any{"transactionHash": other.Hex(), "blockHash": block.Hex(), "blockNumber": "0xa"}
			}
			if mode == "missing" {
				result = nil
			}
		} else if req.Method == "eth_getBlockByNumber" {
			hash := block
			if mode == "reorg" {
				hash = other
			}
			result = map[string]any{"hash": hash.Hex(), "number": "0xa"}
		} else {
			t.Error("unexpected RPC method")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer server.Close()
	client, e := NewExecutionClient("test", server.URL, nil, nil, logrus.New())
	if e != nil {
		t.Fatal(e)
	}
	if e = client.Initialize(context.Background()); e != nil {
		t.Fatal(e)
	}
	hash, e := client.GetPQTransactionInclusion(context.Background(), tx)
	if e != nil || hash != block {
		t.Fatalf("valid inclusion lost: %s %v", hash, e)
	}
	for _, bad := range []string{"wrong-tx", "missing", "reorg"} {
		mode = bad
		if _, e = client.GetPQTransactionInclusion(context.Background(), tx); e == nil {
			t.Fatalf("%s receipt accepted", bad)
		}
	}
}
