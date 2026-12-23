package pqc

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ServiceStatus is self-reported process telemetry, never chain evidence.
// No credential or endpoint is included in this public DTO.
type ServiceStatus struct {
	Configured      bool   `json:"configured"`
	State           string `json:"state"`
	CheckedAt       uint64 `json:"checked_at"`
	Error           string `json:"error,omitempty"`
	ProofProtocol   uint64 `json:"proof_protocol"`
	Profile         string `json:"profile"`
	VerifyingKey    string `json:"verifying_key"`
	Version         uint64 `json:"version"`
	SDKRevision     string `json:"sdk_revision"`
	WorkerSHA256    string `json:"worker_sha256"`
	ProofRequests   uint64 `json:"proof_requests"`
	CompletedProofs uint64 `json:"completed_proofs"`
	FailedProofs    uint64 `json:"failed_proofs"`
	ActiveRequests  uint64 `json:"active_requests"`
	Capacity        uint64 `json:"capacity"`
}

// ReadServiceStatus issues only an authenticated GET /readyz. Both the URL and
// token file come from server configuration, never query strings. Redirects are
// refused; errors deliberately omit server bodies, credentials and filesystem paths.
func ReadServiceStatus(ctx context.Context, endpoint, tokenFile, worker string, profiles ...string) *ServiceStatus {
	out := &ServiceStatus{Configured: endpoint != "", State: "not_configured", CheckedAt: uint64(time.Now().Unix())}
	if endpoint == "" {
		return out
	}
	out.State = "unavailable"
	profile := PrivateProfile
	if len(profiles) > 0 {
		profile = profiles[0]
	}
	if profile == PublicProfile {
		out.Error = "RC3 coordinator telemetry requires a separate operator source"
		return out
	}
	if len(profiles) > 1 || !IsSupportedProfile(profile) {
		out.Error = "Unsupported aggregation status profile"
		return out
	}

	u, err := url.Parse(endpoint)
	digest, e := hex.DecodeString(worker)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || e != nil || len(digest) != 32 {
		out.Error = "Aggregation status configuration is invalid"
		return out
	}
	file, err := os.Open(tokenFile)
	if err != nil {
		out.Error = "Aggregation status credential is unavailable"
		return out
	}
	tokenBytes, err := io.ReadAll(io.LimitReader(file, 130))
	file.Close()
	token := strings.TrimSpace(string(tokenBytes))
	decoded, e := hex.DecodeString(token)
	if err != nil || len(tokenBytes) > 129 || e != nil || len(decoded) != 32 || len(token) != 64 {
		out.Error = "Aggregation status credential is invalid"
		return out
	}
	u.Path = "/readyz"
	callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(callCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		out.Error = "Aggregation status configuration is invalid"
		return out
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(req)
	if err != nil {
		out.Error = "Aggregation status service is unreachable"
		return out
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		out.Error = "Aggregation status service did not return readiness"
		return out
	}
	var wire struct {
		ProofProtocol   uint64 `json:"proofProtocol"`
		Profile         string `json:"profile"`
		VerifyingKey    []byte `json:"verifyingKey"`
		Version         uint64 `json:"version"`
		SDKRevision     string `json:"leanVMRevision"`
		WorkerSHA256    string `json:"workerSHA256"`
		State           string `json:"status"`
		ProofRequests   uint64 `json:"proofRequests"`
		CompletedProofs uint64 `json:"completedProofs"`
		FailedProofs    uint64 `json:"failedProofs"`
		ActiveRequests  uint64 `json:"activeRequests"`
		Capacity        uint64 `json:"capacity"`
	}
	dec := json.NewDecoder(io.LimitReader(response.Body, 16385))
	if err = dec.Decode(&wire); err != nil {
		out.Error = "Aggregation status response is malformed"
		return out
	}
	if err = dec.Decode(new(any)); err != io.EOF {
		out.Error = "Aggregation status response exceeds its bounded document"
		return out
	}
	expectedVersion := uint64(2)
	if IsNativeProfile(profile) {
		expectedVersion = 3
		if wire.ProofProtocol != 5 || wire.Profile != NativeProverProfile || (len(wire.VerifyingKey) != 32 || hex.EncodeToString(wire.VerifyingKey) != NativeVerifyingKey) || response.Header.Get("X-Eth2030-Worker-Sha256") != worker {
			out.State = "identity_mismatch"
			out.Error = "Aggregation service proof profile or verifying key differs from the configured native profile"
			return out
		}
	}
	if wire.Version != expectedVersion || wire.SDKRevision != SDKForProfile(profile) || wire.WorkerSHA256 != worker || wire.State != "ready" || wire.Capacity < 1 || wire.Capacity > 16 || wire.ActiveRequests > wire.Capacity || len(wire.WorkerSHA256) != 64 {
		out.State = "identity_mismatch"
		out.Error = "Aggregation service identity or capacity differs from the configured private profile"
		return out
	}
	out.State = "ready"
	out.ProofProtocol = wire.ProofProtocol
	out.Profile = wire.Profile
	if IsNativeProfile(profile) {
		out.VerifyingKey = hex.EncodeToString(wire.VerifyingKey)
	}
	out.Version = wire.Version
	out.SDKRevision = wire.SDKRevision
	out.WorkerSHA256 = wire.WorkerSHA256
	out.ProofRequests = wire.ProofRequests
	out.CompletedProofs = wire.CompletedProofs
	out.FailedProofs = wire.FailedProofs
	out.ActiveRequests = wire.ActiveRequests
	out.Capacity = wire.Capacity
	return out
}
