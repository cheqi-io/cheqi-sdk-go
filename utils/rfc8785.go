package utils

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

// RFC8785Canonicalize canonicalizes a JSON string according to RFC 8785.
func RFC8785Canonicalize(jsonStr string) (string, error) {
	if strings.TrimSpace(jsonStr) == "" {
		return "", fmt.Errorf("JSON string cannot be null or empty")
	}

	var node interface{}
	if err := json.Unmarshal([]byte(jsonStr), &node); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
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
	case float64:
		return canonicalizeNumber(v)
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
	sort.Strings(keys)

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

func canonicalizeNumber(f float64) string {
	if f == 0 {
		return "0"
	}
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return "null"
	}

	// Check if it's an integer value
	if f == math.Trunc(f) && math.Abs(f) < 1e20 {
		return strconv.FormatInt(int64(f), 10)
	}

	// Use big.Float for precision
	bf := new(big.Float).SetFloat64(f)
	return bf.Text('f', -1)
}

func canonicalizeJSONNumber(n json.Number) string {
	if i, err := n.Int64(); err == nil {
		return strconv.FormatInt(i, 10)
	}
	if f, err := n.Float64(); err == nil {
		return canonicalizeNumber(f)
	}
	return n.String()
}
