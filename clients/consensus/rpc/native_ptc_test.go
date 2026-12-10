package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestNativePTCEventKeepsOriginalFixedWidthObject(t *testing.T) {
	signature := "0x" + "07000000" + strings.Repeat("ab", 1552)
	raw := fmt.Sprintf(`{"validator_index":"9","data":{"beacon_block_root":"0x%s","slot":"42","payload_present":true,"blob_data_available":false},"signature":%q,"auxiliary":{"retained":true}}`, strings.Repeat("12", 32), signature)
	input := []byte(fmt.Sprintf(`{"version":"pq","data":%s}`, raw))
	message, err := parseNativePTCEvent(input)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(message.SignedJSON, []byte(raw)) || message.Message.ValidatorIndex != 9 || message.Message.Data.Slot != 42 || message.Message.NativeXMSSSignature[0] != 7 || message.Message.NativeXMSSSignature[1555] != 0xab {
		t.Fatal("original native vote or authentication lost")
	}
	for i := range input {
		input[i] = 0
	}
	if !bytes.Equal(message.SignedJSON, []byte(raw)) {
		t.Fatal("retained signed object aliases input")
	}
}

func TestNativePTCEventRejectsOtherVersionsWidthsAndIncompleteData(t *testing.T) {
	for _, size := range []int{0, 96, 2404, 1555, 1557} {
		raw := fmt.Sprintf(`{"version":"pq","data":{"validator_index":"9","data":{"beacon_block_root":"0x%s","slot":"42","payload_present":true,"blob_data_available":false},"signature":"0x%s"}}`, strings.Repeat("12", 32), strings.Repeat("00", size))
		if _, err := parseNativePTCEvent([]byte(raw)); err == nil {
			t.Fatalf("accepted width%d", size)
		}
	}
	for _, raw := range []string{`{}`, `{"version":"pq","data":null}`, `{"version":"pq","data":{"signature":"0x00"}}`, `{`, strings.Repeat(" ", MaxNativePTCJSON+1)} {
		if _, err := parseNativePTCEvent([]byte(raw)); err == nil {
			t.Fatal("accepted incomplete/oversized PTC object")
		}
	}
	var good map[string]any
	raw := fmt.Sprintf(`{"version":"gloas","data":{"validator_index":"9","data":{"beacon_block_root":"0x%s","slot":"42","payload_present":true,"blob_data_available":false},"signature":"0x%s"}}`, strings.Repeat("12", 32), strings.Repeat("00", 1556))
	if _, err := parseNativePTCEvent([]byte(raw)); err == nil {
		t.Fatal("native event accepted with BLS version")
	}
	if err := json.Unmarshal([]byte(raw), &good); err != nil {
		t.Fatal(err)
	}
	good["version"] = "pq"
	good["data"].(map[string]any)["data"] = nil
	input, _ := json.Marshal(good)
	if _, err := parseNativePTCEvent(input); err == nil {
		t.Fatal("missing vote data accepted")
	}
}
