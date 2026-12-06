package rpc

import (
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethpandaops/spamoor/txtypes"
)

// DecodeReportedTransaction preserves the node-reported identity while adapting
// ETH2030's explicitly private nested fee JSON to the explorer's Frame model.
// This is presentation decoding, not wire re-encoding or consensus validation.
func DecodeReportedTransaction(raw json.RawMessage) (*txtypes.Transaction, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	if string(fields["type"]) == `"0x6"` && fields["maxFee"] == nil && fields["maxFeePerGas"] == nil && fields["fees"] != nil {
		var fees map[string]json.RawMessage
		if err := json.Unmarshal(fields["fees"], &fees); err != nil {
			return nil, fmt.Errorf("private Frame fees: %w", err)
		}
		if fees["maxFee"] != nil {
			fields["maxFee"] = fees["maxFee"]
			if fields["maxPriorityFeePerGas"] == nil {
				fields["maxPriorityFeePerGas"] = fees["maxPriorityFeePerGas"]
			}
			var frames []map[string]json.RawMessage
			if err := json.Unmarshal(fields["frames"], &frames); err != nil {
				return nil, fmt.Errorf("private Frame frames: %w", err)
			}
			for _, frame := range frames {
				if frame["limits"] == nil {
					continue
				}
				var limits map[string]json.RawMessage
				if err := json.Unmarshal(frame["limits"], &limits); err != nil {
					return nil, fmt.Errorf("private Frame limits: %w", err)
				}
				frame["gasLimit"] = limits["execution"]
				frame["stateLimit"] = limits["state"]
			}
			encodedFrames, err := json.Marshal(frames)
			if err != nil {
				return nil, err
			}
			fields["frames"] = encodedFrames
			raw, err = json.Marshal(fields)
			if err != nil {
				return nil, err
			}
		}
	}
	return txtypes.UnmarshalJSONTx(raw)
}

// PrivateFrameGasLimit reads the node's budget for the frozen private wire
// profile. The public Frame library uses newer intrinsic/floor pricing, so its
// derived budget must not replace this reported quantity in explorer rows.
func PrivateFrameGasLimit(raw json.RawMessage) (uint64, bool, error) {
	var value struct {
		Type string          `json:"type"`
		Fees json.RawMessage `json:"fees"`
		Gas  *hexutil.Uint64 `json:"gas"`
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return 0, false, err
	}
	if value.Type != "0x6" || len(value.Fees) == 0 || string(value.Fees) == "null" {
		return 0, false, nil
	}
	if value.Gas == nil {
		return 0, false, fmt.Errorf("private Frame RPC gas budget missing")
	}
	return uint64(*value.Gas), true, nil
}

// DecodeReportedReceipt retains actual per-frame status and both gas dimensions
// under ETH2030's private frameResults spelling. Other clients are unchanged.
func DecodeReportedReceipt(raw json.RawMessage) (*txtypes.Receipt, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	if string(fields["type"]) == `"0x6"` && fields["frameReceipts"] == nil && fields["frames"] == nil && fields["frameResults"] != nil {
		fields["frameReceipts"] = fields["frameResults"]
		var err error
		raw, err = json.Marshal(fields)
		if err != nil {
			return nil, err
		}
	}
	var receipt txtypes.Receipt
	if err := json.Unmarshal(raw, &receipt); err != nil {
		return nil, err
	}
	return &receipt, nil
}
