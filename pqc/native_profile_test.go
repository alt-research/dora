package pqc

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/spamoor/txtypes"
	"github.com/stretchr/testify/require"
)

func TestNativeServiceIdentityRejectsEachMismatchedBinding(t *testing.T) {
	worker := strings.Repeat("cd", 32)
	token := strings.Repeat("ab", 32)
	path := filepath.Join(t.TempDir(), "token")
	require.NoError(t, os.WriteFile(path, []byte(token), 0600))
	vkBytes, err := hex.DecodeString(NativeVerifyingKey)
	require.NoError(t, err)
	var vk [32]byte
	copy(vk[:], vkBytes)
	mismatch := ""
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		require.Equal(t, "GET", r.Method)
		require.Equal(t, "/readyz", r.URL.Path)
		require.Equal(t, "Bearer "+token, r.Header.Get("Authorization"))
		require.Equal(t, int64(0), r.ContentLength)
		w.Header().Set("X-Eth2030-Worker-Sha256", worker)
		wire := map[string]any{"version": 3, "proofProtocol": 5, "profile": NativeProverProfile, "verifyingKey": vk, "leanVMRevision": NativeSDKRevision, "workerSHA256": worker, "status": "ready", "capacity": 1, "activeRequests": 0, "proofRequests": 7, "completedProofs": 5, "failedProofs": 1}
		switch mismatch {
		case "version":
			wire["version"] = 2
		case "proof":
			wire["proofProtocol"] = 4
		case "profile":
			wire["profile"] = NativeProfile
		case "key":
			wire["verifyingKey"] = [32]byte{}
		case "long-key":
			values := make([]uint64, 33)
			for i, b := range vk {
				values[i] = uint64(b)
			}
			wire["verifyingKey"] = values
		case "sdk":
			wire["leanVMRevision"] = SDKRevision
		case "header":
			w.Header().Del("X-Eth2030-Worker-Sha256")
		case "worker":
			wire["workerSHA256"] = strings.Repeat("ee", 32)
		case "capacity":
			wire["activeRequests"] = 2
		}
		_ = json.NewEncoder(w).Encode(wire)
	}))
	defer srv.Close()
	good := ReadServiceStatus(context.Background(), srv.URL, path, worker, NativeProfile)
	require.Equal(t, "ready", good.State)
	require.Equal(t, uint64(3), good.Version)
	require.Equal(t, uint64(5), good.ProofProtocol)
	require.Equal(t, NativeVerifyingKey, good.VerifyingKey)
	for _, bad := range []string{"version", "proof", "profile", "key", "long-key", "sdk", "header", "worker", "capacity"} {
		mismatch = bad
		out := ReadServiceStatus(context.Background(), srv.URL, path, worker, NativeProfile)
		require.Equal(t, "identity_mismatch", out.State, bad)
		encoded, err := json.Marshal(out)
		require.NoError(t, err)
		require.NotContains(t, string(encoded), token)
		require.NotContains(t, string(encoded), path)
		require.NotContains(t, string(encoded), srv.URL)
	}
	before := calls
	require.NotEqual(t, "ready", ReadServiceStatus(context.Background(), srv.URL, path, worker, "unknown").State)
	require.Equal(t, before, calls)
}

func TestNativeCarriedLeafAndEmptySignatureRemainDistinct(t *testing.T) {
	block := &all.SignedBeaconBlock{}
	wire, leaf := BlockSignature(NativeProfile, block)
	require.Len(t, wire, 1556)
	require.Nil(t, leaf)
	block.NativeXMSSSignature[0] = 0x34
	block.NativeXMSSSignature[1] = 0x12
	block.NativeXMSSSignature[1555] = 0xaa
	block.XMSSSignature[0] = 0x77
	wire, leaf = BlockSignature(NativeProfile, block)
	require.Len(t, wire, 1556)
	require.NotNil(t, leaf)
	require.Equal(t, uint64(4660), *leaf)
	wire, leaf = BlockSignature(PrivateProfile, block)
	require.Len(t, wire, 2404)
	require.NotNil(t, leaf)
	require.Equal(t, uint64(0x77), *leaf)
}

func TestNativeClaimsReceiptModesDoNotMutatePublicOrHistoricalTransactions(t *testing.T) {
	tx := &txtypes.FrameTx{Frames: []*txtypes.Frame{{Mode: 3}, {Mode: 5}, {Mode: 1, Flags: 3}, {Mode: 2}, {Mode: 4}}}
	extra := &txtypes.FrameReceiptExtra{Frames: []*txtypes.FrameReceipt{{Status: 1}, {Status: 1}, {Status: 1}, {Status: 1}, {Status: 0}}}
	for _, profile := range []string{NativeProfile, PrivateProfile} {
		require.Equal(t, []bool{true, true, true, false, false}, DurableFrames(profile, tx, extra))
	}
	require.Equal(t, extra.DurableFrames(tx), DurableFrames("", tx, extra))
	require.Equal(t, txtypes.FrameMode(3), tx.Frames[0].Mode)
	require.Equal(t, txtypes.FrameMode(5), tx.Frames[1].Mode)
	require.Equal(t, txtypes.FrameMode(4), tx.Frames[4].Mode)
	// A failure in PROOF3 does not invent a failing ASSERT in this profile.
	tx.Frames = tx.Frames[:4]
	extra.Frames = extra.Frames[:4]
	extra.Frames[0].Status = 0
	require.Equal(t, []bool{false, true, true, true}, DurableFrames(NativeProfile, tx, extra))
}
