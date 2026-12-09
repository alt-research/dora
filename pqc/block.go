package pqc

// Block contains public explorer data only. Authentication tokens, private keys
// and signer recovery/slashing histories are never read by this view.
type Block struct {
	PayloadCanonical     string            `json:"payload_canonical"`
	IndexedPayloadStatus string            `json:"indexed_payload_status"`
	EnvelopeRoot         string            `json:"envelope_root"`
	Slot                 uint64            `json:"slot"`
	Root                 string            `json:"root"`
	ExecutionHash        string            `json:"execution_hash"`
	ExecutionNumber      uint64            `json:"execution_number"`
	Profile              string            `json:"profile"`
	Orphaned             bool              `json:"orphaned"`
	Finalized            bool              `json:"finalized"`
	PayloadAvailable     bool              `json:"payload_available"`
	Error                string            `json:"error,omitempty"`
	Aggregation          *Aggregation      `json:"aggregation,omitempty" ssz-type:"optional"`
	Commitments          *Commitments      `json:"commitments,omitempty" ssz-type:"optional"`
	BuilderBid           *BuilderBid       `json:"builder_bid,omitempty" ssz-type:"optional"`
	EnvelopeSignature    *SignatureSummary `json:"envelope_signature,omitempty" ssz-type:"optional"`
	Consensus            *Consensus        `json:"consensus,omitempty" ssz-type:"optional"`
	NativePTC            *NativePTCView    `json:"native_ptc,omitempty" ssz-type:"optional"`
	Requests             []*Request        `json:"requests"`
	ParentRequests       []*Request        `json:"parent_requests"`
	RequestCount         uint64            `json:"request_count"`
	ParentRequestCount   uint64            `json:"parent_request_count"`
	RequestsLimited      bool              `json:"requests_limited"`
}

type Consensus struct {
	Proposer              uint64 `json:"proposer"`
	SignatureBytes        uint64 `json:"signature_bytes"`
	SignatureHash         string `json:"signature_hash"`
	LeafAvailable         bool   `json:"leaf_available"`
	LeafIndex             uint64 `json:"leaf_index"`
	VRFLeaf               string `json:"vrf_leaf"`
	VRFProofBytes         uint64 `json:"vrf_proof_bytes"`
	AttestationProofBytes uint64 `json:"attestation_proof_bytes"`
	AttestationProofHash  string `json:"attestation_proof_hash"`
	Attestations          uint64 `json:"attestations"`
}

type Request struct {
	Type                  string `json:"type"`
	Key                   string `json:"key"`
	WithdrawalCredentials string `json:"withdrawal_credentials"`
	VRFRoot               string `json:"vrf_root"`
}

// SignatureSummary describes actual retained public bytes, not verification.
type SignatureSummary struct {
	Family string  `json:"family"`
	Bytes  uint64  `json:"bytes"`
	Hash   string  `json:"hash"`
	Leaf   *uint64 `json:"leaf" ssz-type:"optional"`
	Empty  bool    `json:"empty"`
}
type BuilderBid struct {
	Index                uint64            `json:"index"`
	Slot                 uint64            `json:"slot"`
	ValueGwei            uint64            `json:"value_gwei"`
	ExecutionPaymentGwei uint64            `json:"execution_payment_gwei"`
	GasLimit             uint64            `json:"gas_limit"`
	BlockHash            string            `json:"block_hash"`
	Signature            *SignatureSummary `json:"signature" ssz-type:"optional"`
}
