package utils

import "testing"

func TestDecodeKey_RawBase64(t *testing.T) {
	input := "SGVsbG8gV29ybGQ="
	decoded, err := DecodeKey(input)
	if err != nil {
		t.Fatalf("DecodeKey failed: %v", err)
	}
	if string(decoded) != "Hello World" {
		t.Errorf("decoded = %s, want Hello World", string(decoded))
	}
}

func TestDecodeKey_WithPEMHeaders(t *testing.T) {
	input := `-----BEGIN PUBLIC KEY-----
SGVsbG8gV29ybGQ=
-----END PUBLIC KEY-----`
	decoded, err := DecodeKey(input)
	if err != nil {
		t.Fatalf("DecodeKey failed: %v", err)
	}
	if string(decoded) != "Hello World" {
		t.Errorf("decoded = %s, want Hello World", string(decoded))
	}
}

func TestDecodeKey_WithWhitespace(t *testing.T) {
	input := "  SGVs  bG8g  V29y  bGQ=  "
	decoded, err := DecodeKey(input)
	if err != nil {
		t.Fatalf("DecodeKey failed: %v", err)
	}
	if string(decoded) != "Hello World" {
		t.Errorf("decoded = %s, want Hello World", string(decoded))
	}
}
