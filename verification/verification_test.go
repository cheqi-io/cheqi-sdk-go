package verification

import "testing"

func TestCalculateCheqiReceiptHash_Deterministic(t *testing.T) {
	svc := NewService()

	json1 := `{"b":2,"a":1}`
	json2 := `{"a":1,"b":2}`

	hash1, err := svc.CalculateCheqiReceiptHash(json1)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	hash2, err := svc.CalculateCheqiReceiptHash(json2)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("hashes should be equal for canonically identical JSON")
	}
}

func TestCalculateCheqiReceiptHashFromObject(t *testing.T) {
	svc := NewService()

	obj := map[string]interface{}{
		"name":  "Coffee",
		"price": 5.00,
	}

	hash, err := svc.CalculateCheqiReceiptHashFromObject(obj)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty")
	}
	if len(hash) != 64 {
		t.Errorf("SHA-256 hex should be 64 chars, got %d", len(hash))
	}
}

func TestCanonicalizeCheqiReceipt(t *testing.T) {
	svc := NewService()

	result, err := svc.CanonicalizeCheqiReceipt(`{"z":1,"a":2}`)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	want := `{"a":2,"z":1}`
	if result != want {
		t.Errorf("got %s, want %s", result, want)
	}
}

func TestCalculateUblXmlHash(t *testing.T) {
	svc := NewService()

	hash, err := svc.CalculateUblXmlHash(`<root><child>text</child></root>`)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty")
	}
	if len(hash) != 64 {
		t.Errorf("SHA-256 hex should be 64 chars, got %d", len(hash))
	}
}

func TestCanonicalizeUblXml(t *testing.T) {
	svc := NewService()

	result, err := svc.CanonicalizeUblXml(`<?xml version="1.0"?><root>text</root>`)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	// PI should be stripped
	want := `<root>text</root>`
	if result != want {
		t.Errorf("got %s, want %s", result, want)
	}
}
