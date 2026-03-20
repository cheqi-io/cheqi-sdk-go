package utils

import (
	"encoding/base64"
	"regexp"
	"strings"
)

var pemHeaderFooter = regexp.MustCompile(`-+BEGIN [A-Z ]+KEY-+|-+END [A-Z ]+KEY-+`)

// DecodeKey strips PEM headers/footers and whitespace, then base64-decodes the key.
func DecodeKey(keyString string) ([]byte, error) {
	clean := pemHeaderFooter.ReplaceAllString(keyString, "")
	clean = strings.Join(strings.Fields(clean), "")
	return base64.StdEncoding.DecodeString(clean)
}
