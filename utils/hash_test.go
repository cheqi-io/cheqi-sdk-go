package utils

import "testing"

func TestSHA256Hex(t *testing.T) {
	// Known SHA-256 of empty string
	got := SHA256Hex("")
	want := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if got != want {
		t.Errorf("SHA256Hex('') = %s, want %s", got, want)
	}
}

func TestSHA256Hex_KnownValue(t *testing.T) {
	got := SHA256Hex("hello")
	want := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if got != want {
		t.Errorf("SHA256Hex('hello') = %s, want %s", got, want)
	}
}

func TestSHA256HexBytes(t *testing.T) {
	got := SHA256HexBytes([]byte("hello"))
	want := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if got != want {
		t.Errorf("SHA256HexBytes = %s, want %s", got, want)
	}
}
