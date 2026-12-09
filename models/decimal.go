package models

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Decimal holds an exact JSON decimal lexeme, including trailing zeros.
// Construct it from issuer-supplied text to retain monetary precision.
type Decimal string

func (d *Decimal) UnmarshalJSON(b []byte) error {
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*d = Decimal(n)
	return nil
}

// MarshalJSON emits a plain decimal so the validator and device receive the
// same scale as Java's BigDecimal.toPlainString, including for exponent input.
func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return []byte("null"), nil
	}
	b, err := json.Marshal(json.Number(d))
	if err != nil {
		return nil, err
	}
	literal := string(b)
	negative := strings.HasPrefix(literal, "-")
	unsigned := strings.TrimPrefix(literal, "-")
	at := strings.IndexAny(unsigned, "eE")
	if at < 0 {
		if negative && strings.Trim(unsigned, "0.") == "" {
			return []byte(unsigned), nil
		}
		return b, nil
	}
	exponent, err := strconv.ParseInt(unsigned[at+1:], 10, 32)
	const maxDigits = 2 << 20 // Maximum input size of the receipt validator.
	if err != nil || exponent > maxDigits || exponent < -maxDigits {
		return nil, fmt.Errorf("decimal exponent exceeds receipt size limit")
	}
	whole, fraction, _ := strings.Cut(unsigned[:at], ".")
	digits := whole + fraction
	point := len(whole) + int(exponent)
	var plain string
	switch {
	case point <= 0:
		plain = "0." + strings.Repeat("0", -point) + digits
	case point >= len(digits):
		plain = digits + strings.Repeat("0", point-len(digits))
	default:
		plain = digits[:point] + "." + digits[point:]
	}
	plain = strings.TrimLeft(plain, "0")
	if plain == "" || plain[0] == '.' {
		plain = "0" + plain
	}
	if negative && strings.Trim(plain, "0.") != "" {
		plain = "-" + plain
	}
	return []byte(plain), nil
}

func (d Decimal) positive() bool {
	if _, err := json.Marshal(json.Number(d)); err != nil || d == "" || d[0] == '-' {
		return false
	}
	for _, r := range d {
		if r == 'e' || r == 'E' {
			break
		}
		if r >= '1' && r <= '9' {
			return true
		}
	}
	return false
}
