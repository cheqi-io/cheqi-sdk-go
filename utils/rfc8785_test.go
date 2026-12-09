package utils

import "testing"

func TestRFC8785Canonicalize_SortedKeys(t *testing.T) {
	input := `{"b":2,"a":1}`
	got, err := RFC8785Canonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	want := `{"a":1,"b":2}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRFC8785Canonicalize_NestedObjects(t *testing.T) {
	input := `{"z":{"b":2,"a":1},"a":"first"}`
	got, err := RFC8785Canonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	want := `{"a":"first","z":{"a":1,"b":2}}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRFC8785Canonicalize_Array(t *testing.T) {
	input := `[3,1,2]`
	got, err := RFC8785Canonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	// Arrays preserve order per RFC 8785
	want := `[3,1,2]`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRFC8785Canonicalize_NullBoolValues(t *testing.T) {
	input := `{"a":null,"b":true,"c":false}`
	got, err := RFC8785Canonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	want := `{"a":null,"b":true,"c":false}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRFC8785Canonicalize_StringEscaping(t *testing.T) {
	input := `{"key":"hello\nworld"}`
	got, err := RFC8785Canonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	want := `{"key":"hello\nworld"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRFC8785Canonicalize_EmptyInput(t *testing.T) {
	_, err := RFC8785Canonicalize("")
	if err == nil {
		t.Error("expected error for empty input")
	}
}

func TestRFC8785Canonicalize_IntegerNumbers(t *testing.T) {
	input := `{"a":1.0,"b":42}`
	got, err := RFC8785Canonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	// Java preserves the decimal point of floating JSON nodes.
	want := `{"a":1.0,"b":42}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRFC8785Hash_Deterministic(t *testing.T) {
	input := `{"b":2,"a":1}`
	hash1, err := RFC8785Hash(input)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}

	// Same content, different key order should produce same hash
	input2 := `{"a":1,"b":2}`
	hash2, err := RFC8785Hash(input2)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("hashes should be equal for canonically identical JSON: %s != %s", hash1, hash2)
	}
}
