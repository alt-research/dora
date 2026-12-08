package pqc

import "github.com/ethpandaops/spamoor/txtypes"

func AssertMode(profile string) uint8 {
	if IsSupportedProfile(profile) {
		return 4
	}
	return uint8(txtypes.FrameModeAssert)
}

// DurableFrames adapts the explicitly selected claims-mode numbering for the
// existing receipt presentation algorithm. The original transaction is never
// mutated or re-encoded: PROOF3 and dependency5 cannot become ASSERT3.
func DurableFrames(profile string, tx *txtypes.FrameTx, extra *txtypes.FrameReceiptExtra) []bool {
	if !IsSupportedProfile(profile) {
		return extra.DurableFrames(tx)
	}
	view := *tx
	view.Frames = make([]*txtypes.Frame, len(tx.Frames))
	for i, frame := range tx.Frames {
		if frame == nil {
			view.Frames[i] = &txtypes.Frame{}
			continue
		}
		copyFrame := *frame
		switch uint8(frame.Mode) {
		case 3, 5:
			copyFrame.Mode = txtypes.FrameModeDefault
		case 4:
			copyFrame.Mode = txtypes.FrameModeAssert
		}
		view.Frames[i] = &copyFrame
	}
	return extra.DurableFrames(&view)
}
