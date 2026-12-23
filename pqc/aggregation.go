// Package pqc derives presentation data from the explicitly selected private
// PQ/8288 wire. It does not replace the execution layer's signature verifier.
package pqc

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math/bits"
	"sort"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

const (
	PrivateProfile = "pq8288-87000095-sighash-v1"
	SDKRevision    = "17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b"
	MaxProofBytes  = 1 << 20
	maxWireBytes   = 8 << 20
	maxRows        = 128
)

var sphincsVerifier = common.HexToAddress("0x00000000000000000000000000000000000081a3")

type Claim struct {
	Key     string `json:"key"`
	Message string `json:"message"`
}

type Declaration struct {
	Frame             uint64 `json:"frame"`
	Verifier          string `json:"verifier"`
	Scheme            string `json:"scheme"`
	Key               string `json:"key"`
	EncodedMessage    string `json:"encoded_message"`
	Message           string `json:"message"`
	UsesSignatureHash bool   `json:"uses_signature_hash"`
	Witness           string `json:"witness"`
	SignatureBytes    uint64 `json:"signature_bytes"`
	AggregateCoverage bool   `json:"aggregate_coverage"`
}

type Transaction struct {
	SignatureHash   string         `json:"signature_hash,omitempty"`
	Sender          string         `json:"sender,omitempty"`
	NonceKeys       []string       `json:"nonce_keys,omitempty"`
	NonceSeq        uint64         `json:"nonce_seq"`
	AssertCount     uint64         `json:"assert_count"`
	RecentRootCount uint64         `json:"recent_root_count"`
	Index           uint64         `json:"index"`
	Hash            string         `json:"hash"`
	WireBytes       uint64         `json:"wire_bytes"`
	FrameCount      uint64         `json:"frame_count"`
	Declarations    []*Declaration `json:"declarations"`
	Error           string         `json:"error,omitempty"`
}

type Aggregation struct {
	Guest string `json:"guest,omitempty"`

	DependencyCount         uint64 `json:"dependency_count,omitempty"`
	AggregateReferenceBytes uint64 `json:"aggregate_reference_bytes,omitempty"`
	ProofDeltaBytes         int64  `json:"proof_delta_bytes,omitempty"`

	Native                 bool           `json:"native"`
	Profile                string         `json:"profile"`
	Supported              bool           `json:"supported"`
	Status                 string         `json:"status"`
	Error                  string         `json:"error,omitempty"`
	ProofBytes             uint64         `json:"proof_bytes"`
	ProofHash              string         `json:"proof_hash"`
	DependenciesHash       string         `json:"dependencies_hash"`
	ClaimCount             uint64         `json:"claim_count"`
	DeclarationCount       uint64         `json:"declaration_count"`
	InlineCount            uint64         `json:"inline_count"`
	StrippedCount          uint64         `json:"stripped_count"`
	DeclaredSignatureBytes uint64         `json:"declared_signature_bytes"`
	TransactionCount       uint64         `json:"transaction_count"`
	PQTransactionCount     uint64         `json:"pq_transaction_count"`
	Claims                 []*Claim       `json:"claims"`
	Transactions           []*Transaction `json:"transactions"`
	RowsLimited            bool           `json:"rows_limited"`
}

type pair struct{ message, key common.Hash }

// Analyze reports wire facts and a derived statement, never cryptographic
// validity. Empty inline blocks and unavailable required proofs remain distinct.
func Analyze(profile string, wires [][]byte, proof []byte) *Aggregation {
	return AnalyzeForTransaction(profile, wires, proof, "")
}

// AnalyzeForTransaction keeps one requested transaction beyond the page limit
// without truncating the block-wide dependency union.
func AnalyzeForTransaction(profile string, wires [][]byte, proof []byte, requested string) *Aggregation {
	a := &Aggregation{Native: IsNativeProfile(profile), Profile: profile, Supported: IsSupportedProfile(profile), Status: "unsupported", ProofBytes: uint64(len(proof)), TransactionCount: uint64(len(wires)), Claims: []*Claim{}, Transactions: []*Transaction{}}
	if !a.Supported {
		return a
	}
	if len(proof) > MaxProofBytes {
		a.Status = "inconsistent"
		a.Error = "Dependency proof exceeds the 1 MiB profile limit"
		return a
	}
	a.ProofHash = crypto.Keccak256Hash(proof).Hex()
	missing := map[pair]bool{}
	publicRows := map[string]*Declaration{}
	allDeclarations := []*Declaration{}
	totalWire := uint64(0)
	wireBudget := uint64(maxWireBytes)
	if HasDependencyFrames(profile) {
		wireBudget = 64 << 20
	}
	for index, raw := range wires {
		totalWire += uint64(len(raw))
		if totalWire > wireBudget {
			a.Error = "Transaction wire exceeds the supported block display budget"
			break
		}
		tx, err := decodeProfileTransaction(profile, raw)
		if err != nil {
			a.Error = "A transaction could not be decoded for this private profile"
			if profile == PublicProfile {
				a.Error = fmt.Sprintf("Transaction %d: %v", index, err)
			}
		}
		if tx == nil {
			continue
		}
		tx.Index = uint64(index)
		if len(tx.Declarations) > 0 {
			a.PQTransactionCount++
		}
		for _, d := range tx.Declarations {
			a.DeclarationCount++
			sum, carry := bits.Add64(a.DeclaredSignatureBytes, d.SignatureBytes, 0)
			if carry != 0 {
				a.Error = "Declared signature byte count overflow"
				break
			}
			a.DeclaredSignatureBytes = sum
			if profile == PublicProfile {
				if d.Witness == "aggregate" {
					publicRows[publicRow(d)] = d
					a.DependencyCount++
					d.AggregateCoverage = true
				} else {
					a.InlineCount++
				}
				continue
			}
			p := pair{common.HexToHash(d.Message), common.HexToHash(d.Key)}
			if d.Witness == "aggregate" {
				missing[p] = true
				a.StrippedCount++
			} else {
				a.InlineCount++
			}
			allDeclarations = append(allDeclarations, d)
		}
		if len(a.Transactions) < maxRows {
			a.Transactions = append(a.Transactions, tx)
		} else {
			if requested != "" && tx.Hash == requested && len(a.Transactions) == maxRows {
				a.Transactions = append(a.Transactions, tx)
			}
			a.RowsLimited = true
		}
	}
	if a.Error != "" {
		a.Status = "unsupported"
		return a
	}
	ordered := make([]pair, 0, len(missing))
	for p := range missing {
		ordered = append(ordered, p)
	}
	sort.Slice(ordered, func(i, j int) bool {
		if IsNativeProfile(profile) {
			if c := bytes.Compare(ordered[i].key[:], ordered[j].key[:]); c != 0 {
				return c < 0
			}
			return bytes.Compare(ordered[i].message[:], ordered[j].message[:]) < 0
		}
		if c := bytes.Compare(ordered[i].message[:], ordered[j].message[:]); c != 0 {
			return c < 0
		}
		return bytes.Compare(ordered[i].key[:], ordered[j].key[:]) < 0
	})
	statement := make([]byte, 0, len(ordered)*64)
	for _, p := range ordered {
		if IsNativeProfile(profile) {
			statement = append(statement, p.key[:]...)
			statement = append(statement, p.message[:]...)
		} else {
			statement = append(statement, p.message[:]...)
			statement = append(statement, p.key[:]...)
		}
		if len(a.Claims) < maxRows {
			a.Claims = append(a.Claims, &Claim{Key: p.key.Hex(), Message: p.message.Hex()})
		} else {
			a.RowsLimited = true
		}
	}
	a.ClaimCount = uint64(len(ordered))
	if profile == PublicProfile {
		keys := make([]string, 0, len(publicRows))
		for row := range publicRows {
			keys = append(keys, row)
		}
		sort.Strings(keys)
		for _, row := range keys {
			statement = append(statement, row...)
			d := publicRows[row]
			if len(a.Claims) < maxRows {
				a.Claims = append(a.Claims, &Claim{Key: d.Key, Message: d.Message})
			} else {
				a.RowsLimited = true
			}
		}
		a.ClaimCount = uint64(len(keys))
		a.Guest = PublicGuest
		a.AggregateReferenceBytes = a.ClaimCount * signatureWidth
		a.ProofDeltaBytes = int64(a.AggregateReferenceBytes) - int64(a.ProofBytes)
	}
	a.DependenciesHash = crypto.Keccak256Hash(statement).Hex()
	for _, d := range allDeclarations {
		d.AggregateCoverage = missing[pair{common.HexToHash(d.Message), common.HexToHash(d.Key)}]
	}
	switch {
	case a.ClaimCount > 0 && len(proof) > 0:
		a.Status = "aggregate"
	case a.ClaimCount > 0:
		a.Status = "proof_unavailable"
		a.ProofHash = ""
	case len(proof) > 0:
		a.Status = "inconsistent"
		a.Error = "Nonempty proof has no stripped signature dependencies"
		if profile == PublicProfile {
			a.Error = "Unexpected proof without Mode 5 declarations"
		}
	case a.InlineCount > 0:
		a.Status = "inline"
	default:
		a.Status = "no_dependencies"
	}
	return a
}

func decodeTransaction(raw []byte) (*Transaction, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty transaction")
	}
	if raw[0] != 6 {
		return nil, nil
	}
	tx := &Transaction{WireBytes: uint64(len(raw)), Declarations: []*Declaration{}}
	fail := func(err error) (*Transaction, error) {
		tx.Error = err.Error()
		tx.Declarations = nil
		return tx, err
	}
	var fields []rlp.RawValue
	if err := rlp.DecodeBytes(raw[1:], &fields); err != nil {
		return fail(err)
	}
	if len(fields) != 6 {
		return fail(fmt.Errorf("unsupported Frame envelope"))
	}
	var frames []rlp.RawValue
	if err := rlp.DecodeBytes(fields[3], &frames); err != nil {
		return fail(err)
	}
	tx.FrameCount = uint64(len(frames))
	canonical := make([]rlp.RawValue, len(frames))
	for i, frame := range frames {
		var f []rlp.RawValue
		if err := rlp.DecodeBytes(frame, &f); err != nil || len(f) != 6 {
			return fail(fmt.Errorf("invalid private frame %d", i))
		}
		var mode uint8
		if err := rlp.DecodeBytes(f[0], &mode); err != nil {
			return fail(err)
		}
		if mode != 3 {
			canonical[i] = frame
			continue
		}
		var flags uint64
		if err := rlp.DecodeBytes(f[1], &flags); err != nil {
			return fail(err)
		}
		var target []byte
		if err := rlp.DecodeBytes(f[2], &target); err != nil {
			return fail(err)
		}
		kind, _, _, err := rlp.Split(f[5])
		if err != nil {
			return fail(err)
		}
		var prefix []byte
		var size uint64
		witness := "inline"
		var metadata []any
		if kind == rlp.List {
			var meta []rlp.RawValue
			if err := rlp.DecodeBytes(f[5], &meta); err != nil || len(meta) != 2 || flags != 0 {
				return fail(fmt.Errorf("unsupported stripped declaration"))
			}
			if err := rlp.DecodeBytes(meta[0], &prefix); err != nil {
				return fail(err)
			}
			if err := rlp.DecodeBytes(meta[1], &size); err != nil {
				return fail(err)
			}
			if !bytes.Equal(target, sphincsVerifier[:]) || size != 7740 {
				return fail(fmt.Errorf("unsupported stripped verifier or signature size"))
			}
			witness = "aggregate"
			metadata = []any{prefix, size}
		} else {
			var data []byte
			if err := rlp.DecodeBytes(f[5], &data); err != nil {
				return fail(err)
			}
			if len(data) < 64 {
				return fail(fmt.Errorf("short proof declaration"))
			}
			prefix = data[:64]
			size = uint64(len(data) - 64)
			metadata = []any{prefix, size}
			if flags&8 != 0 {
				metadata = append(metadata, crypto.Keccak256(data[64:]))
			}
		}
		if len(prefix) != 64 {
			return fail(fmt.Errorf("invalid claim prefix"))
		}
		f[5], err = rlp.EncodeToBytes(metadata)
		if err != nil {
			return fail(err)
		}
		canonical[i], err = rlp.EncodeToBytes(f)
		if err != nil {
			return fail(err)
		}
		if bytes.Equal(target, sphincsVerifier[:]) {
			if size != 7740 || bytes.Equal(prefix[:32], make([]byte, 32)) {
				return fail(fmt.Errorf("invalid private SPHINCS declaration"))
			}
			tx.Declarations = append(tx.Declarations, &Declaration{Frame: uint64(i), Verifier: sphincsVerifier.Hex(), Scheme: "leanSPHINCS", Key: hexData(prefix[:32]), EncodedMessage: hexData(prefix[32:]), UsesSignatureHash: bytes.Equal(prefix[32:], make([]byte, 32)), Witness: witness, SignatureBytes: size})
		}
	}
	var err error
	fields[3], err = rlp.EncodeToBytes(canonical)
	if err != nil {
		return fail(err)
	}
	encoded, err := rlp.EncodeToBytes(fields)
	if err != nil {
		return fail(err)
	}
	tx.Hash = crypto.Keccak256Hash(append([]byte{6}, encoded...)).Hex()
	for _, d := range tx.Declarations {
		if d.UsesSignatureHash {
			d.Message = tx.Hash
		} else {
			d.Message = d.EncodedMessage
		}
	}
	return tx, nil
}

func hexData(data []byte) string { return "0x" + hex.EncodeToString(data) }

// PrivateHeaderRLP extends the existing fork header with the two private8288
// commitments. Callers compare its hash with the payload/bid identity.
func PrivateHeaderRLP(baseHeaderRLP []byte, a *Aggregation) ([]byte, error) {
	if a == nil || !a.Supported || a.Error != "" || a.DependenciesHash == "" || a.ProofHash == "" {
		return nil, fmt.Errorf("private aggregation statement unavailable")
	}
	var fields []rlp.RawValue
	if err := rlp.DecodeBytes(baseHeaderRLP, &fields); err != nil {
		return nil, err
	}
	if len(fields) != 23 {
		return nil, fmt.Errorf("expected the private fork's 23 base header fields")
	}
	for _, s := range []string{a.ProofHash, a.DependenciesHash} {
		v, err := rlp.EncodeToBytes(common.HexToHash(s))
		if err != nil {
			return nil, err
		}
		fields = append(fields, v)
	}
	encoded, err := rlp.EncodeToBytes(fields)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

// PrivateHeaderHash hashes the complete private header without changing its
// existing base fields or expected consensus identity.
func PrivateHeaderHash(baseHeaderRLP []byte, a *Aggregation) (common.Hash, error) {
	encoded, err := PrivateHeaderRLP(baseHeaderRLP, a)
	if err != nil {
		return common.Hash{}, err
	}
	return crypto.Keccak256Hash(encoded), nil
}

// TransactionID reads the selected private profile's full/stripped shared ID.
// Other EIP-2718 envelopes retain the hash of their exact opaque bytes.
func TransactionID(profile string, wire []byte) (common.Hash, error) {
	if !IsSupportedProfile(profile) {
		return common.Hash{}, fmt.Errorf("unsupported private profile")
	}
	if len(wire) == 0 {
		return common.Hash{}, fmt.Errorf("empty transaction")
	}
	if wire[0] != 6 {
		return crypto.Keccak256Hash(wire), nil
	}
	tx, err := decodeProfileTransaction(profile, wire)
	if err != nil {
		return common.Hash{}, err
	}
	return common.HexToHash(tx.Hash), nil
}
