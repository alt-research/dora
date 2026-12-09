package beacon

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/ethpandaops/dora/clients/consensus/rpc"
	v1 "github.com/ethpandaops/go-eth2-client/api/v1"
)

// PIL1 is a local crash-copy format, not consensus SSZ. Historical BLS copies
// remain the exact SignedInclusionList SSZ. Its first offset is100, so this magic
// cannot alias a valid historical copy. Native bytes retain their full family.
var inclusionAuthMagic = []byte("PIL1")

const maxNativeInclusionAuthBytes = 64 << 20

func (cache *inclusionListCache) marshalInclusionAuthentication(list *rpc.SignedInclusionList) ([]byte, error) {
	if list == nil || list.Message == nil || !rpc.ValidInclusionListSignatureSize(len(list.Signature)) {
		return nil, fmt.Errorf("invalid inclusion list authentication")
	}
	if len(list.Signature) == 96 {
		legacy := &v1.SignedInclusionList{Message: list.Message}
		copy(legacy.Signature[:], list.Signature)
		return cache.indexer.dynSsz.MarshalSSZ(legacy)
	}
	total := 6 + len(list.Signature) + 52 // native header, signature and unsigned message fixed fields
	for _, tx := range list.Message.Transactions {
		if len(tx) > maxNativeInclusionAuthBytes-total-4 {
			return nil, fmt.Errorf("native inclusion list crash copy exceeds byte budget")
		}
		total += 4 + len(tx)
	}
	message, err := cache.indexer.dynSsz.MarshalSSZ(list.Message)
	if err != nil {
		return nil, err
	}
	if len(message)+6+len(list.Signature) > maxNativeInclusionAuthBytes {
		return nil, fmt.Errorf("native inclusion list crash copy exceeds byte budget")
	}
	out := append([]byte(nil), inclusionAuthMagic...)
	out = binary.BigEndian.AppendUint16(out, uint16(len(list.Signature)))
	out = append(out, list.Signature...)
	return append(out, message...), nil
}

func (cache *inclusionListCache) unmarshalInclusionAuthentication(data []byte) (*rpc.SignedInclusionList, error) {
	if !bytes.HasPrefix(data, inclusionAuthMagic) {
		legacy := &v1.SignedInclusionList{}
		if err := cache.indexer.dynSsz.UnmarshalSSZ(legacy, data); err != nil {
			return nil, err
		}
		return rpc.InclusionListFromLegacy(legacy), nil
	}
	if len(data) < 6 || len(data) > maxNativeInclusionAuthBytes {
		return nil, fmt.Errorf("invalid native inclusion list crash copy length")
	}
	size := int(binary.BigEndian.Uint16(data[4:6]))
	if size == 96 || !rpc.ValidInclusionListSignatureSize(size) || size > len(data)-6 {
		return nil, fmt.Errorf("invalid native inclusion list signature family/length")
	}
	message := &v1.InclusionList{}
	if err := cache.indexer.dynSsz.UnmarshalSSZ(message, data[6+size:]); err != nil {
		return nil, err
	}
	return &rpc.SignedInclusionList{Message: message, Signature: append([]byte(nil), data[6:6+size]...)}, nil
}
