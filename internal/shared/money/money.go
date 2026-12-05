// Package money holds the exact numeric types used across 21M.
// No float is ever used for persisted values or calculations.
package money

import (
	"errors"
	"math/big"
	"strconv"
	"strings"
)

// SatsPerBTC is the number of satoshis in one bitcoin.
const SatsPerBTC int64 = 100_000_000

// MaxSats is the maximum supply (21M BTC) in sats; used as a sanity bound.
const MaxSats int64 = 21_000_000 * SatsPerBTC

// RateScale is the fixed-point scale of Rate (6 decimal places).
const RateScale int64 = 1_000_000

// Sats is an amount of bitcoin in satoshis.
type Sats int64

// Cents is an amount of fiat money (BRL or USD) in cents.
type Cents int64

// Rate is a BRL-per-USD exchange rate scaled by RateScale (5.123456 → 5123456).
type Rate int64

var (
	ErrEmpty         = errors.New("valor vazio")
	ErrInvalidFormat = errors.New("formato inválido")
	ErrTooPrecise    = errors.New("casas decimais demais")
	ErrNegative      = errors.New("valor negativo")
	ErrTooLarge      = errors.New("valor grande demais")
)

// ParseBTC parses a BTC amount like "0.00123456" or "0,00123456" into sats.
// At most 8 decimal places are accepted; a single '.' or ',' is the decimal separator.
func ParseBTC(s string) (Sats, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}
	if strings.HasPrefix(s, "-") {
		return 0, ErrNegative
	}
	s = strings.ReplaceAll(s, ",", ".")
	v, err := parseFixed(s, 8)
	if err != nil {
		return 0, err
	}
	if v > MaxSats {
		return 0, ErrTooLarge
	}
	return Sats(v), nil
}

// ParseSats parses an integer amount of sats. Spaces, '.', ',' and '_' are
// accepted as digit-group separators ("1.234.567" → 1234567).
func ParseSats(s string) (Sats, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}
	if strings.HasPrefix(s, "-") {
		return 0, ErrNegative
	}
	s = strings.NewReplacer(" ", "", ".", "", ",", "", "_", "").Replace(s)
	v, err := parseFixed(s, 0)
	if err != nil {
		return 0, err
	}
	if v > MaxSats {
		return 0, ErrTooLarge
	}
	return Sats(v), nil
}

// ParseBRL parses a fiat amount written in pt-BR or plain notation into cents:
// "1.234,56", "1234,56", "1234.56", "R$ 1.234", "1.234" (→ 1234,00).
func ParseBRL(s string) (Cents, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimSpace(strings.TrimPrefix(s, "R$"))
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, ErrEmpty
	}
	if strings.HasPrefix(s, "-") {
		return 0, ErrNegative
	}
	norm, err := normalizeDecimal(s, 2)
	if err != nil {
		return 0, err
	}
	v, err := parseFixed(norm, 2)
	if err != nil {
		return 0, err
	}
	return Cents(v), nil
}

// ParseRate parses a BRL-per-USD rate such as "5,71" or "5.712345" (max 6 decimals).
func ParseRate(s string) (Rate, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}
	if strings.HasPrefix(s, "-") {
		return 0, ErrNegative
	}
	s = strings.ReplaceAll(s, ",", ".")
	v, err := parseFixed(s, 6)
	if err != nil {
		return 0, err
	}
	if v == 0 {
		return 0, ErrInvalidFormat
	}
	return Rate(v), nil
}

// normalizeDecimal turns a pt-BR/en formatted number into "digits[.digits]".
// When both separators appear, the last one is the decimal separator. When a
// single kind appears, it is decimal only if it occurs once and is followed by
// at most maxDecimals digits; otherwise it is a thousands separator.
func normalizeDecimal(s string, maxDecimals int) (string, error) {
	lastDot, lastComma := strings.LastIndex(s, "."), strings.LastIndex(s, ",")
	switch {
	case lastDot >= 0 && lastComma >= 0:
		dec := byte('.')
		thou := ","
		if lastComma > lastDot {
			dec, thou = ',', "."
		}
		s = strings.ReplaceAll(s, thou, "")
		if strings.Count(s, string(dec)) != 1 {
			return "", ErrInvalidFormat
		}
		return strings.Replace(s, string(dec), ".", 1), nil
	case lastDot >= 0 || lastComma >= 0:
		sep := "."
		if lastComma >= 0 {
			sep = ","
		}
		idx := strings.LastIndex(s, sep)
		frac := len(s) - idx - 1
		if strings.Count(s, sep) == 1 && frac <= maxDecimals {
			return strings.Replace(s, sep, ".", 1), nil
		}
		// thousands grouping: every group after the first must have 3 digits
		parts := strings.Split(s, sep)
		for _, p := range parts[1:] {
			if len(p) != 3 {
				return "", ErrInvalidFormat
			}
		}
		return strings.Join(parts, ""), nil
	default:
		return s, nil
	}
}

// parseFixed parses "digits[.digits]" into an int64 scaled by 10^decimals.
func parseFixed(s string, decimals int) (int64, error) {
	intPart, frac, hasDot := strings.Cut(s, ".")
	if intPart == "" && (!hasDot || frac == "") {
		return 0, ErrInvalidFormat
	}
	if hasDot && frac == "" {
		return 0, ErrInvalidFormat
	}
	if !allDigits(intPart) || !allDigits(frac) {
		return 0, ErrInvalidFormat
	}
	if len(frac) > decimals {
		return 0, ErrTooPrecise
	}
	frac += strings.Repeat("0", decimals-len(frac))
	if intPart == "" {
		intPart = "0"
	}
	v, err := strconv.ParseInt(intPart+frac, 10, 64)
	if err != nil {
		return 0, ErrTooLarge
	}
	return v, nil
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// BTCString formats sats as a plain decimal BTC string with 8 places ("0.00123456").
func (s Sats) BTCString() string {
	neg := s < 0
	v := int64(s)
	if neg {
		v = -v
	}
	out := strconv.FormatInt(v/SatsPerBTC, 10) + "." + pad(v%SatsPerBTC, 8)
	if neg {
		return "-" + out
	}
	return out
}

// String formats cents as a plain decimal string with 2 places ("1234.56").
func (c Cents) String() string {
	neg := c < 0
	v := int64(c)
	if neg {
		v = -v
	}
	out := strconv.FormatInt(v/100, 10) + "." + pad(v%100, 2)
	if neg {
		return "-" + out
	}
	return out
}

// String formats a rate as a plain decimal string with 6 places ("5.712345").
func (r Rate) String() string {
	return strconv.FormatInt(int64(r)/RateScale, 10) + "." + pad(int64(r)%RateScale, 6)
}

func pad(v int64, width int) string {
	s := strconv.FormatInt(v, 10)
	if len(s) < width {
		s = strings.Repeat("0", width-len(s)) + s
	}
	return s
}

// MulDiv returns round(a*b/c) with half-up rounding, computed without overflow.
// c must be non-zero.
func MulDiv(a, b, c int64) int64 {
	n := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	return roundDiv(n, big.NewInt(c))
}

func roundDiv(n, d *big.Int) int64 {
	r := new(big.Rat).SetFrac(n, d)
	// half-up away from zero
	num, den := r.Num(), r.Denom()
	q, m := new(big.Int).QuoRem(num, den, new(big.Int))
	twice := new(big.Int).Mul(new(big.Int).Abs(m), big.NewInt(2))
	if twice.Cmp(den) >= 0 {
		if num.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q.Int64()
}

// ValueOf returns the fiat value (cents) of an amount of sats at a price
// expressed in cents per 1 BTC.
func ValueOf(s Sats, pricePerBTC Cents) Cents {
	return Cents(MulDiv(int64(s), int64(pricePerBTC), SatsPerBTC))
}

// BRLToUSD converts BRL cents to USD cents using a BRL-per-USD rate.
func BRLToUSD(brl Cents, r Rate) Cents {
	return Cents(MulDiv(int64(brl), RateScale, int64(r)))
}

// PricePerBTC returns cost/BTC in cents (average price) for a total cost and
// amount of sats. Returns 0 when sats is 0.
func PricePerBTC(cost Cents, s Sats) Cents {
	if s == 0 {
		return 0
	}
	return Cents(MulDiv(int64(cost), SatsPerBTC, int64(s)))
}

// RatioPPM returns round(num/den * 1_000_000): a ratio in parts per million,
// i.e. a percentage with 4 decimal places (12.3456 % → 123456).
// Returns 0 when den is 0.
func RatioPPM(num, den int64) int64 {
	if den == 0 {
		return 0
	}
	return MulDiv(num, 1_000_000, den)
}
