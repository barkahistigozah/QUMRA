package qris

import (
	"strings"
	"testing"
)

func TestGenerateDynamicPayloadAddsAmountBeforeCountryAndRefreshesCRC(t *testing.T) {
	staticPayload := "0002010102115204581253033605802ID5905QUMRA6007JAKARTA6304ABCD"

	payload, err := GenerateDynamicPayload(staticPayload, 170000)

	if err != nil {
		t.Fatalf("generate dynamic payload: %v", err)
	}
	if !strings.Contains(payload, "5406170000") {
		t.Fatalf("expected amount tag 54 with 170000, got %s", payload)
	}
	if strings.Count(payload, "54") != 1 {
		t.Fatalf("expected one amount tag, got %s", payload)
	}
	if !strings.HasSuffix(payload[:len(payload)-4], "6304") {
		t.Fatalf("expected refreshed CRC tag before checksum, got %s", payload)
	}
	if payload == staticPayload {
		t.Fatalf("expected dynamic payload to differ from static payload")
	}
}

func TestGenerateDynamicPayloadRejectsInvalidPayload(t *testing.T) {
	if _, err := GenerateDynamicPayload("not-qris", 25000); err == nil {
		t.Fatalf("expected invalid payload error")
	}
}

func TestGenerateDynamicPayloadSupportsLargeInt64Amount(t *testing.T) {
	staticPayload := "0002010102115204581253033605802ID5905QUMRA6007JAKARTA6304ABCD"

	payload, err := GenerateDynamicPayload(staticPayload, 2500000000)

	if err != nil {
		t.Fatalf("generate dynamic payload: %v", err)
	}
	if !strings.Contains(payload, "54102500000000") {
		t.Fatalf("expected amount tag with 2500000000, got %s", payload)
	}
}
