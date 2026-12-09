package rpc

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestBidEventRetainsAllAuthenticationFamilies(t *testing.T) {
	var original map[string]json.RawMessage
	if err := json.Unmarshal([]byte(bidEventPayload), &original); err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{96, 2404, 1556} {
		for _, wrapped := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/wrapped=%v", size, wrapped), func(t *testing.T) {
				signature := make([]byte, size)
				signature[0] = 7
				signature[size-1] = 19
				original["signature"], _ = json.Marshal("0x" + hex.EncodeToString(signature))
				original["private_auxiliary"] = json.RawMessage(`{"retained":true}`)
				raw, err := json.Marshal(original)
				if err != nil {
					t.Fatal(err)
				}
				input := append([]byte(nil), raw...)
				if wrapped {
					version := "gloas"
					if size != 96 {
						version = "pq"
					}
					input = []byte(fmt.Sprintf(`{"version":%q,"data":%s}`, version, raw))
				}
				bid, err := parseExecutionPayloadBidEvent(input)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(bid.Signature, signature) || !bytes.Equal(bid.SignedJSON, raw) || bid.Message.Slot != 168775 {
					t.Fatal("signed bid bytes/message lost")
				}
				for i := range input {
					input[i] = 0
				}
				if !bytes.Equal(bid.Signature, signature) || !bytes.Equal(bid.SignedJSON, raw) {
					t.Fatal("retained evidence aliases input")
				}
			})
		}
	}
}

func TestBidEventRejectsMalformedAuthentication(t *testing.T) {
	var original map[string]json.RawMessage
	if err := json.Unmarshal([]byte(bidEventPayload), &original); err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{0, 95, 97, 1555, 1557, 2403, 2405} {
		original["signature"], _ = json.Marshal("0x" + strings.Repeat("00", size))
		raw, _ := json.Marshal(original)
		if _, err := parseExecutionPayloadBidEvent(raw); err == nil {
			t.Fatalf("accepted signature size%d", size)
		}
	}
	original["signature"], _ = json.Marshal("0x" + strings.Repeat("00", 1556))
	raw, _ := json.Marshal(original)
	wrongVersion := []byte(fmt.Sprintf(`{"version":"gloas","data":%s}`, raw))
	if _, err := parseExecutionPayloadBidEvent(wrongVersion); err == nil {
		t.Fatal("XMSS accepted in explicit BLS version")
	}
	for _, raw := range [][]byte{[]byte(`{}`), []byte(`{"message":null,"signature":"0x00"}`), bytes.Repeat([]byte(" "), MaxSignedBidJSON+1), []byte(`{"data":null}`)} {
		if _, err := parseExecutionPayloadBidEvent(raw); err == nil {
			t.Fatal("accepted malformed/oversized event")
		}
	}
}
