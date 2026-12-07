package pqc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceStatusIsReadOnlyAuthenticatedBoundedAndNeverExposesSecrets(t *testing.T) {
	token := strings.Repeat("ab", 32)
	worker := strings.Repeat("cd", 32)
	path := filepath.Join(t.TempDir(), "token")
	if e := os.WriteFile(path, []byte(token+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
	mode := "ready"
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "GET" || r.URL.Path != "/readyz" || r.ContentLength != 0 || r.Header.Get("Authorization") != "Bearer "+token {
			t.Error("unexpected proving request or authentication")
		}
		if mode == "redirect" {
			w.Header().Set("Location", "/v1/proofs")
			w.WriteHeader(302)
			return
		}
		if mode == "failure" {
			w.WriteHeader(503)
			w.Write([]byte(token))
			return
		}
		if mode == "oversize" {
			w.Write([]byte(`{"status":"` + strings.Repeat("x", 20000) + `"}`))
			return
		}
		if mode == "trailing" {
			w.Write([]byte(`{} {}`))
			return
		}
		sdk := SDKRevision
		if mode == "wrong-sdk" {
			sdk = "different"
		}
		json.NewEncoder(w).Encode(map[string]any{"version": 2, "leanVMRevision": sdk, "workerSHA256": worker, "status": "ready", "capacity": 2, "activeRequests": 1, "proofRequests": 7, "completedProofs": 5, "failedProofs": 1})
	}))
	defer server.Close()
	good := ReadServiceStatus(context.Background(), server.URL, path, worker)
	if good.State != "ready" || good.CompletedProofs != 5 || good.ActiveRequests != 1 || good.Capacity != 2 {
		t.Fatalf("status lost: %+v", good)
	}
	for _, bad := range []string{"redirect", "failure", "oversize", "trailing", "wrong-sdk"} {
		mode = bad
		before := calls
		out := ReadServiceStatus(context.Background(), server.URL, path, worker)
		if out.State == "ready" || calls != before+1 {
			t.Fatalf("%s accepted or redirected: %+v", bad, out)
		}
		raw, _ := json.Marshal(out)
		if strings.Contains(string(raw), token) || strings.Contains(string(raw), path) || strings.Contains(string(raw), server.URL) {
			t.Fatalf("secret/endpoint leaked: %s", raw)
		}
	}
	before := calls
	for _, endpoint := range []string{server.URL + "/v1/proofs", server.URL + "?token=" + token, "http://user:password@localhost", "file:///tmp/token"} {
		if out := ReadServiceStatus(context.Background(), endpoint, path, worker); out.State == "ready" || out.Error == "" {
			t.Fatalf("unsafe endpoint: %+v", out)
		}
	}
	if calls != before {
		t.Fatal("invalid configuration made a request")
	}
	if out := ReadServiceStatus(context.Background(), "", path, worker); out.Configured || out.State != "not_configured" {
		t.Fatal("absent telemetry is not unavailable chain evidence")
	}
	if out := ReadServiceStatus(context.Background(), server.URL, path+"missing", worker); out.State == "ready" {
		t.Fatal("missing token accepted")
	}
	if e := os.WriteFile(path, []byte(strings.Repeat("a", 1000)), 0600); e != nil {
		t.Fatal(e)
	}
	if out := ReadServiceStatus(context.Background(), server.URL, path, worker); out.State == "ready" || calls != before {
		t.Fatal("oversize token accepted")
	}
}
