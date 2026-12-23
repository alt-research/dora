package pqc

import (
	"bytes"
	"fmt"
	"io"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethpandaops/dora/clients/consensus/rc3"
	"golang.org/x/crypto/sha3"
)

// PublicProfile selects an EL wire format on a Gloas/BLS network. It must
// never select either of the historical XMSS consensus codecs.
const PublicProfile = rc3.Profile
const PublicVerifierRevision = "c61a17c4349fc810cb3715cf6d7ae71a871da365"
const PublicGuest = "8d75bdc7762686b7002339e5d941c786cbd65e541e48b97baf396225b915d87d"
const dependencyWidth = 90
const signatureWidth = 5646

func HasDependencyFrames(profile string) bool {
	return profile == PublicProfile || IsNativeProfile(profile)
}

// Only a contiguous 3* 5* prefix may introduce claims. Preserve the original
// order and duplicates here, then derive the sorted union at block scope.
type publicPrefix struct{ ordinary, dependency bool }

func (p *publicPrefix) frame(tx *Transaction, i int, f NativeFrame, canonical []rlp.RawValue, digests *[]byte) error {
	if f.Mode != 3 && f.Mode != 5 {
		p.ordinary = true
		return nil
	}
	if p.ordinary || f.Mode == 3 && p.dependency || f.Flags != 0 || f.Value.Sign() != 0 || f.Limits.State != 0 {
		return fmt.Errorf("invalid public proof prefix or fields at frame %d", i)
	}
	data := f.Data
	if f.Mode == 5 {
		p.dependency = true
		n := len(data) / dependencyWidth
		if len(f.Target) != 0 || n == 0 || n > 256 || len(data)%dependencyWidth != 0 || f.Limits.Execution != 3000*uint64(n) {
			return fmt.Errorf("invalid RC3 dependency width, target or limits")
		}
		for len(data) > 0 {
			d := data[:dependencyWidth]
			data = data[dependencyWidth:]
			if !bytes.Equal(d[:20], sphincsVerifier[:]) || d[20] != 36 || d[21] != 32 || allZero(d[22:58]) {
				return fmt.Errorf("invalid RC3 dependency")
			}
			tx.Declarations = append(tx.Declarations, &Declaration{Frame: uint64(i), Verifier: sphincsVerifier.Hex(), Scheme: "leanSPHINCS", Key: hexData(d[22:58]), EncodedMessage: hexData(d[58:]), UsesSignatureHash: allZero(d[58:]), Witness: "aggregate", SignatureBytes: signatureWidth})
		}
		return nil
	}
	if len(data) < 2 {
		return fmt.Errorf("truncated RC3 claim")
	}
	k, m := int(data[0]), int(data[1])
	end := 2 + k + m
	if k < 32 || k > 64 || m < 32 || m > 64 || len(data) < end || allZero(data[2:2+k]) {
		return fmt.Errorf("invalid RC3 claim lengths or key")
	}
	verifier := common.HexToAddress(tx.Sender)
	if len(f.Target) > 0 {
		verifier = common.BytesToAddress(f.Target)
	}
	claim, proof := data[:end], data[end:]
	scheme := "Inline verifier"
	switch verifier {
	case sphincsVerifier:
		if k != 36 || m != 32 || len(proof) != signatureWidth || f.Limits.Execution < 21300 {
			return fmt.Errorf("invalid inline leanSPHINCS declaration")
		}
		scheme = "leanSPHINCS"
	case common.HexToAddress("0x81a1"):
		if k != 32 || m != 32 || len(proof) != 65 || f.Limits.Execution < 3100 {
			return fmt.Errorf("invalid secp256k1 declaration")
		}
		scheme = "secp256k1"
	}
	msg := claim[2+k:]
	tx.Declarations = append(tx.Declarations, &Declaration{Frame: uint64(i), Verifier: verifier.Hex(), Scheme: scheme, Key: hexData(claim[2 : 2+k]), EncodedMessage: hexData(msg), UsesSignatureHash: (m == 32 || m == 40) && allZero(msg), Witness: "inline", SignatureBytes: uint64(len(proof))})
	var err error
	canonical[i], err = rlp.EncodeToBytes([]any{f.Mode, f.Flags, f.Target, f.Limits, f.Value, []any{claim, uint64(len(proof))}})
	if err != nil {
		return err
	}
	*digests = append(*digests, crypto.Keccak256(proof)...)
	return nil
}

func allZero(raw []byte) bool { return len(bytes.Trim(raw, "\x00")) == 0 }

// H32 is the first 32 bytes of the same squeeze as H40. A generic
// contract claim may request H40, while the v6 guest always uses H32.
func publicSigningHash(encoded []byte) ([40]byte, error) {
	var h [40]byte
	sponge := sha3.NewLegacyKeccak256()
	sponge.Write([]byte{6})
	sponge.Write(encoded)
	_, err := io.ReadFull(sponge.(io.Reader), h[:])
	return h, err
}

// Keep the full verifier and both key halves in the projection. In
// particular a 36-byte public key cannot pass through common.Hash.
func publicRow(d *Declaration) string {
	return string(sphincsVerifier[:]) + "\x24\x20" + string(common.FromHex(d.Key)) + string(common.FromHex(d.Message))
}
