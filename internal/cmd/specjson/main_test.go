package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompareSpecs(t *testing.T) {
	const original = "responses: {'200': {description: OK}, '401': {description: Unauthorized}}\nitems: [one, two]"
	for _, tc := range []struct {
		name, spec string
		equal      bool
	}{
		{"reordered mappings", "items: [one, two]\nresponses: {'401': {description: Unauthorized}, '200': {description: OK}}", true},
		{"changed response", strings.Replace(original, "Unauthorized", "OK", 1), false},
		{"removed response", strings.Replace(original, ", '401': {description: Unauthorized}", "", 1), false},
		{"reordered sequence", strings.Replace(original, "[one, two]", "[two, one]", 1), false},
		{"changed scalar type", strings.Replace(original, "OK", "true", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var a, b bytes.Buffer
			if err := canonicalize(strings.NewReader(original), &a); err != nil {
				t.Fatal(err)
			}
			if err := canonicalize(strings.NewReader(tc.spec), &b); err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(a.Bytes(), b.Bytes()) != tc.equal {
				t.Errorf("unexpected comparison:\n%s\n%s", a.String(), b.String())
			}
		})
	}
}
