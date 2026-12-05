package money

import (
	"errors"
	"testing"
)

func TestParseBTC(t *testing.T) {
	cases := []struct {
		in   string
		want Sats
		err  error
	}{
		{"1", 100_000_000, nil},
		{"0.00123456", 123_456, nil},
		{"0,00123456", 123_456, nil},
		{" 0.5 ", 50_000_000, nil},
		{".5", 50_000_000, nil},
		{"0.00000001", 1, nil},
		{"21000000", Sats(MaxSats), nil},
		{"21000000.00000001", 0, ErrTooLarge},
		{"0.000000001", 0, ErrTooPrecise},
		{"", 0, ErrEmpty},
		{"-1", 0, ErrNegative},
		{"1.", 0, ErrInvalidFormat},
		{"1.2.3", 0, ErrInvalidFormat},
		{"abc", 0, ErrInvalidFormat},
		{"1e8", 0, ErrInvalidFormat},
	}
	for _, c := range cases {
		got, err := ParseBTC(c.in)
		if !errors.Is(err, c.err) || got != c.want {
			t.Errorf("ParseBTC(%q) = %d, %v; want %d, %v", c.in, got, err, c.want, c.err)
		}
	}
}

func TestParseSats(t *testing.T) {
	cases := []struct {
		in   string
		want Sats
		err  error
	}{
		{"123456", 123456, nil},
		{"1.234.567", 1234567, nil},
		{"1 234 567", 1234567, nil},
		{"1_000", 1000, nil},
		{"", 0, ErrEmpty},
		{"-5", 0, ErrNegative},
		{"12a", 0, ErrInvalidFormat},
	}
	for _, c := range cases {
		got, err := ParseSats(c.in)
		if !errors.Is(err, c.err) || got != c.want {
			t.Errorf("ParseSats(%q) = %d, %v; want %d, %v", c.in, got, err, c.want, c.err)
		}
	}
}

func TestParseBRL(t *testing.T) {
	cases := []struct {
		in   string
		want Cents
		err  error
	}{
		{"1.234,56", 123456, nil},
		{"1234,56", 123456, nil},
		{"1234.56", 123456, nil},
		{"1,234.56", 123456, nil},
		{"R$ 1.234,5", 123450, nil},
		{"1.234", 123400, nil},
		{"1.234.567", 123456700, nil},
		{"0", 0, nil},
		{"0,01", 1, nil},
		{"100", 10000, nil},
		{"12,345", 1234500, nil},
		{"1,2345", 0, ErrInvalidFormat},
		{"1.234,567", 0, ErrTooPrecise},
		{"", 0, ErrEmpty},
		{"R$", 0, ErrEmpty},
		{"-10", 0, ErrNegative},
		{"1.23.4", 0, ErrInvalidFormat},
	}
	for _, c := range cases {
		got, err := ParseBRL(c.in)
		if !errors.Is(err, c.err) || got != c.want {
			t.Errorf("ParseBRL(%q) = %d, %v; want %d, %v", c.in, got, err, c.want, c.err)
		}
	}
}

func TestParseRate(t *testing.T) {
	if r, err := ParseRate("5,71"); err != nil || r != 5_710_000 {
		t.Fatalf("got %d %v", r, err)
	}
	if r, err := ParseRate("5.712345"); err != nil || r != 5_712_345 {
		t.Fatalf("got %d %v", r, err)
	}
	if _, err := ParseRate("0"); !errors.Is(err, ErrInvalidFormat) {
		t.Fatalf("zero rate must be invalid, got %v", err)
	}
	if _, err := ParseRate("5.1234567"); !errors.Is(err, ErrTooPrecise) {
		t.Fatalf("got %v", err)
	}
}

func TestFormatting(t *testing.T) {
	if got := Sats(123_456).BTCString(); got != "0.00123456" {
		t.Errorf("got %s", got)
	}
	if got := Sats(150_000_000).BTCString(); got != "1.50000000" {
		t.Errorf("got %s", got)
	}
	if got := Cents(-5).String(); got != "-0.05" {
		t.Errorf("got %s", got)
	}
	if got := Rate(5_712_345).String(); got != "5.712345" {
		t.Errorf("got %s", got)
	}
}

func TestArithmetic(t *testing.T) {
	// 0.5 BTC at R$ 600.000,00 → R$ 300.000,00
	if got := ValueOf(50_000_000, 60_000_000); got != 30_000_000 {
		t.Errorf("ValueOf = %d", got)
	}
	// Max supply at a huge price must not overflow intermediate math.
	if got := ValueOf(Sats(MaxSats), 1_000_000_000_00); got != Cents(21_000_000*1_000_000_000_00) {
		t.Errorf("ValueOf max = %d", got)
	}
	// R$ 571,23 at 5.7123 BRL/USD → US$ 100,00 (rounded)
	if got := BRLToUSD(57_123, 5_712_300); got != 10_000 {
		t.Errorf("BRLToUSD = %d", got)
	}
	// Paid R$ 100,00 for 0.0001 BTC → R$ 1.000.000,00 / BTC
	if got := PricePerBTC(10_000, 10_000); got != 100_000_000 {
		t.Errorf("PricePerBTC = %d", got)
	}
	if got := PricePerBTC(10_000, 0); got != 0 {
		t.Errorf("PricePerBTC zero = %d", got)
	}
	// 12.3456 %
	if got := RatioPPM(12_345_600, 100_000_000); got != 123_456 {
		t.Errorf("RatioPPM = %d", got)
	}
	// rounding half-up, also for negatives
	if got := MulDiv(1, 1, 2); got != 1 {
		t.Errorf("MulDiv(1,1,2) = %d", got)
	}
	if got := MulDiv(-1, 1, 2); got != -1 {
		t.Errorf("MulDiv(-1,1,2) = %d", got)
	}
	if got := MulDiv(1, 1, 3); got != 0 {
		t.Errorf("MulDiv(1,1,3) = %d", got)
	}
}
