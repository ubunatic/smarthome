package fritzbox_test

import (
	"testing"

	"github.com/ubunatic/smarthome/internal/fritzbox"
)

func TestCalculateResponseMD5(t *testing.T) {
	// Known AVM test vector or simple check
	challenge := "1234567z"
	password := "pass"
	resp, err := fritzbox.CalculateResponse(challenge, password)
	if err != nil {
		t.Fatalf("CalculateResponse failed: %v", err)
	}
	if len(resp) == 0 {
		t.Errorf("expected non-empty response")
	}
}

func TestCalculateResponsePBKDF2(t *testing.T) {
	challenge := "2$60000$0a2ab878e9efc0d1a15ae115a87965e6$6000$e58a6dc4affced605170701b601085cb"
	password := "secret"
	resp, err := fritzbox.CalculateResponse(challenge, password)
	if err != nil {
		t.Fatalf("CalculateResponse failed: %v", err)
	}
	if len(resp) == 0 {
		t.Errorf("expected non-empty response")
	}
}
