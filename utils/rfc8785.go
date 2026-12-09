package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// RFC8785Canonicalize canonicalizes a JSON string according to RFC 8785.
func RFC8785Canonicalize(jsonStr string) (string, error) {
	if strings.TrimSpace(jsonStr) == "" {
		return "", fmt.Errorf("JSON string cannot be null or empty")
	}

	var node interface{}
	decoder := json.NewDecoder(strings.NewReader(jsonStr))
	decoder.UseNumber()
	if err := decoder.Decode(&node); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return "", fmt.Errorf("unexpected trailing JSON")
	}
	return canonicalizeNode(node), nil
}

// RFC8785CanonicalizeObject canonicalizes a Go object by first marshaling to JSON.
func RFC8785CanonicalizeObject(obj interface{}) (string, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return "", fmt.Errorf("failed to marshal object: %w", err)
	}
	return RFC8785Canonicalize(string(data))
}

// RFC8785Hash canonicalizes JSON and returns its SHA-256 hash.
func RFC8785Hash(jsonStr string) (string, error) {
	canonical, err := RFC8785Canonicalize(jsonStr)
	if err != nil {
		return "", err
	}
	return SHA256Hex(canonical), nil
}

func canonicalizeNode(node interface{}) string {
	switch v := node.(type) {
	case map[string]interface{}:
		return canonicalizeObject(v)
	case []interface{}:
		return canonicalizeArray(v)
	case string:
		return canonicalizeString(v)
	case json.Number:
		return canonicalizeJSONNumber(v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case nil:
		return "null"
	default:
		return "null"
	}
}

func canonicalizeObject(obj map[string]interface{}) string {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return slices.Compare(utf16.Encode([]rune(keys[i])), utf16.Encode([]rune(keys[j]))) < 0
	})

	var sb strings.Builder
	sb.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(canonicalizeString(key))
		sb.WriteByte(':')
		sb.WriteString(canonicalizeNode(obj[key]))
	}
	sb.WriteByte('}')
	return sb.String()
}

func canonicalizeArray(arr []interface{}) string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i, elem := range arr {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(canonicalizeNode(elem))
	}
	sb.WriteByte(']')
	return sb.String()
}

func canonicalizeString(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, c := range s {
		switch c {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\b':
			sb.WriteString(`\b`)
		case '\f':
			sb.WriteString(`\f`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if c < 0x20 {
				sb.WriteString(fmt.Sprintf(`\u%04x`, c))
			} else {
				sb.WriteRune(c)
			}
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

func canonicalizeJSONNumber(n json.Number) string {
	// Jackson preserves arbitrarily large integral nodes and renders floating
	// nodes through BigDecimal.valueOf(double).toPlainString().
	if !strings.ContainsAny(n.String(), ".eE") {
		if n == "-0" {
			return "0"
		}
		return n.String()
	}
	f, err := n.Float64()
	if err != nil {
		return n.String()
	}
	if f == 0 {
		return "0.0"
	}
	plain := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(plain, ".") && f < 1e7 && f > -1e7 {
		return plain + ".0"
	}
	return plain
}
