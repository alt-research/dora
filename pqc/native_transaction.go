package pqc

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

// NativeFrame records public wire facts. Decoding never grants execution or
// cryptographic validity and never changes the retained transaction bytes.
type NativeFrame struct {
	Mode   uint8
	Flags  uint8
	Target []byte
	Limits struct {
		Execution uint64
		State     uint64
	}
	Value *big.Int
	Data  []byte
}

func decodeNativeTransaction(raw []byte) (*Transaction, error) {
	return decodeFrameEnvelope(raw, false)
}

func decodeFrameEnvelope(raw []byte, public bool) (*Transaction, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty transaction")
	}
	if raw[0] != 6 {
		return nil, nil
	}
	tx := &Transaction{WireBytes: uint64(len(raw)), Declarations: []*Declaration{}, NonceKeys: []string{}}
	fail := func(err error) (*Transaction, error) { tx.Error = err.Error(); tx.Declarations = nil; return tx, err }
	if len(raw) > 64<<20 {
		return fail(fmt.Errorf("native transaction display budget"))
	}
	var fields []rlp.RawValue
	if err := rlp.DecodeBytes(raw[1:], &fields); err != nil {
		return fail(err)
	}
	if len(fields) != 7 && (public || len(fields) != 6) {
		return fail(fmt.Errorf("unsupported native Frame envelope"))
	}
	// Both retained native snapshots are understood. The current genesis uses
	// seven fields, including empty reserved or nonempty keyed nonce_keys.
	shift := len(fields) - 6
	var chain big.Int
	if err := rlp.DecodeBytes(fields[0], &chain); err != nil || chain.BitLen() > 256 {
		return fail(fmt.Errorf("invalid native chain ID"))
	}
	if shift == 1 {
		var keys []*big.Int
		if err := rlp.DecodeBytes(fields[1], &keys); err != nil || len(keys) > 16 {
			return fail(fmt.Errorf("invalid keyed nonce list"))
		}
		if public && len(keys) > 0 {
			return fail(fmt.Errorf("RC3 requires reserved empty nonce keys"))
		}
		for i, key := range keys {
			if key == nil || key.Sign() <= 0 || key.BitLen() > 256 || i > 0 && keys[i-1].Cmp(key) >= 0 {
				return fail(fmt.Errorf("noncanonical nonce keys"))
			}
			tx.NonceKeys = append(tx.NonceKeys, "0x"+key.Text(16))
		}
	}
	if err := rlp.DecodeBytes(fields[1+shift], &tx.NonceSeq); err != nil {
		return fail(err)
	}
	var sender []byte
	if err := rlp.DecodeBytes(fields[2+shift], &sender); err != nil || len(sender) != 20 {
		return fail(fmt.Errorf("invalid native sender"))
	}
	tx.Sender = common.BytesToAddress(sender).Hex()
	var frameWires []rlp.RawValue
	if err := rlp.DecodeBytes(fields[3+shift], &frameWires); err != nil || len(frameWires) < 1 || len(frameWires) > 64 {
		return fail(fmt.Errorf("invalid native frame count"))
	}
	var fees []*big.Int
	if err := rlp.DecodeBytes(fields[4+shift], &fees); err != nil || len(fees) != 2 {
		return fail(fmt.Errorf("invalid native fees"))
	}
	for _, fee := range fees {
		if fee == nil || fee.BitLen() > 256 {
			return fail(fmt.Errorf("invalid native fee value"))
		}
	}
	var blobs []common.Hash
	if err := rlp.DecodeBytes(fields[5+shift], &blobs); err != nil {
		return fail(err)
	}
	tx.FrameCount = uint64(len(frameWires))
	canonical := append([]rlp.RawValue(nil), frameWires...)
	var digests []byte
	assertSeen := false
	var prefix publicPrefix
	for i, wire := range frameWires {
		var frame NativeFrame
		if err := rlp.DecodeBytes(wire, &frame); err != nil {
			return fail(err)
		}
		if frame.Mode > 5 || len(frame.Target) != 0 && len(frame.Target) != 20 || frame.Value == nil || frame.Value.BitLen() > 256 || assertSeen && frame.Mode != 4 {
			return fail(fmt.Errorf("invalid native frame%d", i))
		}
		assertSeen = assertSeen || frame.Mode == 4
		if frame.Mode == 4 {
			tx.AssertCount++
		}
		if frame.Mode == 1 && bytes.Equal(frame.Target, common.HexToAddress("0x8272D9679689Ea2f307140CdF9002D27dC00Ffff").Bytes()) {
			tx.RecentRootCount++
		}
		if public {
			if err := prefix.frame(tx, i, frame, canonical, &digests); err != nil {
				return fail(err)
			}
			continue
		}
		if frame.Mode == 5 {
			n := len(frame.Data) / 96
			if n < 1 || n > 256 || len(frame.Data)%96 != 0 || len(frame.Target) != 0 || frame.Flags != 0 || frame.Value.Sign() != 0 || frame.Limits.State != 0 || frame.Limits.Execution != uint64(n)*3000 {
				return fail(fmt.Errorf("invalid mode5 declaration fields"))
			}
			if i > 0 {
				var previous NativeFrame
				if err := rlp.DecodeBytes(frameWires[i-1], &previous); err != nil || previous.Flags&4 != 0 {
					return fail(fmt.Errorf("mode5 cannot join an atomic batch"))
				}
			}
			for j := 0; j < n; j++ {
				triple := frame.Data[j*96 : (j+1)*96]
				if !bytes.Equal(triple[:31], make([]byte, 31)) || triple[31] != 0x10 {
					return fail(fmt.Errorf("unknown or reserved dependency scheme"))
				}
				tx.Declarations = append(tx.Declarations, &Declaration{Frame: uint64(i), Scheme: "leanSPHINCS", Key: hexData(triple[64:96]), EncodedMessage: hexData(triple[32:64]), UsesSignatureHash: bytes.Equal(triple[32:64], make([]byte, 32)), Witness: "aggregate"})
			}
		}
		if frame.Mode == 3 {
			if len(frame.Data) < 64 || frame.Flags & ^uint8(8) != 0 {
				return fail(fmt.Errorf("invalid latest PROOF declaration"))
			}
			prefix := frame.Data[:64]
			proof := frame.Data[64:]
			var parts []rlp.RawValue
			if err := rlp.DecodeBytes(wire, &parts); err != nil {
				return fail(err)
			}
			metadata := []any{prefix, uint64(len(proof))}
			digest := crypto.Keccak256(proof)
			digests = append(digests, digest...)
			if frame.Flags&8 != 0 {
				metadata = append(metadata, digest)
			}
			var err error
			parts[5], err = rlp.EncodeToBytes(metadata)
			if err != nil {
				return fail(err)
			}
			canonical[i], err = rlp.EncodeToBytes(parts)
			if err != nil {
				return fail(err)
			}
			if bytes.Equal(frame.Target, sphincsVerifier[:]) {
				if len(proof) != 7740 || bytes.Equal(prefix[:32], make([]byte, 32)) {
					return fail(fmt.Errorf("invalid native SPHINCS proof shape"))
				}
				tx.Declarations = append(tx.Declarations, &Declaration{Frame: uint64(i), Verifier: sphincsVerifier.Hex(), Scheme: "leanSPHINCS", Key: hexData(prefix[:32]), EncodedMessage: hexData(prefix[32:]), UsesSignatureHash: bytes.Equal(prefix[32:], make([]byte, 32)), Witness: "inline", SignatureBytes: uint64(len(proof))})
			}
		}
	}
	var err error
	fields[3+shift], err = rlp.EncodeToBytes(canonical)
	if err != nil {
		return fail(err)
	}
	encoded, err := rlp.EncodeToBytes(fields)
	if err != nil {
		return fail(err)
	}
	var h40 [40]byte
	var signing common.Hash
	if public {
		h40, err = publicSigningHash(encoded)
		if err != nil {
			return fail(err)
		}
		signing = common.BytesToHash(h40[:32])
	} else {
		signing = crypto.Keccak256Hash([]byte{6}, encoded)
	}
	tx.SignatureHash = signing.Hex()
	preimage, err := rlp.EncodeToBytes([]any{signing, crypto.Keccak256(digests)})
	if err != nil {
		return fail(err)
	}
	tx.Hash = crypto.Keccak256Hash([]byte{6}, preimage).Hex()
	for _, d := range tx.Declarations {
		if d.UsesSignatureHash {
			d.Message = tx.SignatureHash
			if public && len(d.EncodedMessage) == 82 {
				d.Message = hexData(h40[:])
			}
		} else {
			d.Message = d.EncodedMessage
		}
	}
	return tx, nil
}

func decodeProfileTransaction(profile string, raw []byte) (*Transaction, error) {
	if profile == PublicProfile {
		return decodeFrameEnvelope(raw, true)
	}
	if !IsNativeProfile(profile) {
		return decodeTransaction(raw)
	}
	tx, err := decodeNativeTransaction(raw)
	if err != nil || tx == nil || profile != NativeProfile {
		return tx, err
	}
	var fields []rlp.RawValue
	if err = rlp.DecodeBytes(raw[1:], &fields); err != nil || len(fields) != 7 {
		err = fmt.Errorf("current native genesis requires reserved/keyed nonce_keys")
		tx.Error = err.Error()
		tx.Declarations = nil
		return tx, err
	}
	return tx, nil
}
