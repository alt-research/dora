package rpc

import (
	"encoding/json"
	"fmt"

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
			var err error
			raw, err = json.Marshal(fields)
			if err != nil {
				return nil, err
			}
		}
	}
	return txtypes.UnmarshalJSONTx(raw)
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
