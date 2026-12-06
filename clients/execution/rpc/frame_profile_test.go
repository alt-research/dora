package rpc

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestPrivateFrameBudgetScope(t *testing.T) {
	for _, raw := range []string{`{"type":"0x2","gas":"0x5208"}`, `{"type":"0x6","gas":"0x5208","maxFee":"0x1"}`} {
		_, private, err := PrivateFrameGasLimit(json.RawMessage(raw))
		require.NoError(t, err)
		require.False(t, private)
	}
	for _, raw := range []string{`{"type":"0x6","fees":{"maxFee":"0x1"}}`, `{"type":"0x6","fees":{"maxFee":"0x1"},"gas":"bad"}`} {
		_, _, err := PrivateFrameGasLimit(json.RawMessage(raw))
		require.Error(t, err)
	}
}
