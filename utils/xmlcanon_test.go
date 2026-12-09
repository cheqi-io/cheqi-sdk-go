package utils

import "testing"

func TestXMLCanonicalize_Basic(t *testing.T) {
	input := `<?xml version="1.0"?><root><child>text</child></root>`
	got, err := XMLCanonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	// Processing instruction should be stripped
	want := `<root><child>text</child></root>`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestXMLCanonicalize_EmptyInput(t *testing.T) {
	_, err := XMLCanonicalize("")
	if err == nil {
		t.Error("expected error for empty input")
	}
}

func TestXMLCanonicalize_SortedAttributes(t *testing.T) {
	input := `<root z="3" a="1" m="2"/>`
	got, err := XMLCanonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	want := `<root a="1" m="2" z="3"></root>`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestXMLCanonicalHash_Deterministic(t *testing.T) {
	xml1 := `<?xml version="1.0"?><root><a>1</a></root>`
	xml2 := `<root><a>1</a></root>`

	hash1, err := XMLCanonicalHash(xml1)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	hash2, err := XMLCanonicalHash(xml2)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("hashes should be equal after canonicalization: %s != %s", hash1, hash2)
	}
}

func TestXMLCanonicalize_EscapesSpecialChars(t *testing.T) {
	input := `<root attr="a&amp;b">x &lt; y</root>`
	got, err := XMLCanonicalize(input)
	if err != nil {
		t.Fatalf("canonicalize failed: %v", err)
	}
	want := `<root attr="a&amp;b">x &lt; y</root>`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestXMLCanonicalizeUBLNamespacesAndIndentation(t *testing.T) {
	input := "<Invoice xmlns=\"urn:test:invoice\" xmlns:a=\"urn:test:common\" xmlns:b=\"urn:test:unused\">\n  <a:Name>Cheqi  BV</a:Name>\n</Invoice>"
	want := `<Invoice xmlns="urn:test:invoice"><a:Name xmlns:a="urn:test:common">Cheqi  BV</a:Name></Invoice>`
	got, err := XMLCanonicalize(input)
	if err != nil || got != want {
		t.Fatalf("got %q (%v), want %q", got, err, want)
	}
}
