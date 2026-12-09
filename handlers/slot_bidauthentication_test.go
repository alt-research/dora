package handlers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethpandaops/dora/db"
	"github.com/ethpandaops/dora/dbtypes"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/dora/templates"
	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
	"github.com/jmoiron/sqlx"
)

func TestSignedBidJSONSurvivesDatabaseReopen(t *testing.T) {
	cfg := &types.DatabaseConfig{Engine: "sqlite", Sqlite: &types.SqliteDatabaseConfig{File: filepath.Join(t.TempDir(), "bids.sqlite")}}
	db.MustInitDB(cfg)
	if err := db.ApplyEmbeddedDbSchema(-2); err != nil {
		db.MustCloseDB()
		t.Fatal(err)
	}
	sig := make([]byte, 1556)
	sig[4] = 1 // Nonempty native authentication with carried leaf zero.
	raw := []byte(fmt.Sprintf(`{"message":{"slot":"42"},"signature":"0x%s"}`, hex.EncodeToString(sig)))
	digest := sha256.Sum256(raw)
	item := &dbtypes.BidAuthentication{WireID: digest[:], Slot: 42, Observer: "cl-1", SeenOffset: -7, Signature: sig, SignedJSON: raw}
	if err := db.RunDBTransaction(func(tx *sqlx.Tx) error { return db.InsertBidAuthentication(item, tx) }); err != nil {
		db.MustCloseDB()
		t.Fatal(err)
	}
	db.MustCloseDB()
	db.MustInitDB(cfg)
	defer db.MustCloseDB()
	req := httptest.NewRequest("GET", "/slot/42/bidseen?authentication=1", nil)
	res := httptest.NewRecorder()
	serveBidAuthentication(res, req, 42)
	var output struct {
		Observations []*models.BidAuthentication `json:"observations"`
		Verification string                      `json:"verification"`
		HasMore      bool                        `json:"has_more"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &output); err != nil {
		t.Fatal(err)
	}
	if res.Code != 200 || output.HasMore || len(output.Observations) != 1 {
		t.Fatalf("unexpected observation response %d %s", res.Code, res.Body)
	}
	entry := output.Observations[0]
	if entry.SignedJSON != string(raw) || entry.Signature != "0x"+hex.EncodeToString(sig) || entry.Authentication.Family != "leanXMSS SDK0.22" || entry.Authentication.Leaf == nil || *entry.Authentication.Leaf != 0 || entry.Authentication.Empty || entry.SeenOffset != -7 {
		t.Fatal("durable native authentication lost or misrepresented")
	}
	if !strings.Contains(output.Verification, "no independent signature verification") {
		t.Fatal("unsupported verification claim")
	}
	res = httptest.NewRecorder()
	serveBidAuthentication(res, httptest.NewRequest("GET", "/?offset=-1", nil), 42)
	if res.Code != 400 {
		t.Fatal("invalid offset accepted")
	}
	db.MustCloseDB()
	res = httptest.NewRecorder()
	serveBidAuthentication(res, req, 42)
	if res.Code != 503 {
		t.Fatal("unavailable evidence reported as empty success")
	}
	// Reopen so the deferred cleanup owns active handles.
	db.MustInitDB(cfg)
}

func TestNativeBidFactsTemplatePreservesZeroLeafAndObservationBoundary(t *testing.T) {
	old := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = old }()
	raw, err := templates.Files.ReadFile("slot/bids.html")
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.New("bids").Funcs(utils.GetTemplateFuncs()).Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	sig := make([]byte, 1556)
	sig[4] = 1
	data := &models.SlotPageData{Slot: 42, Block: &models.SlotPageBlockData{BidAuthentications: []*models.BidAuthentication{{Observer: "<cl-1>", Authentication: pqc.SummarizeSignature(sig)}}}}
	var out bytes.Buffer
	if err := view.ExecuteTemplate(&out, "block_bids", data); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{"leanXMSS SDK0.22", "1556 bytes", "leaf 0", "not independently verified", "authentication=1", "&lt;cl-1&gt;"} {
		if !strings.Contains(text, want) {
			t.Fatalf("native bid fact missing: %s", want)
		}
	}
	if strings.Contains(text, "empty authentication") {
		t.Fatal("nonempty leaf zero became empty")
	}
}
