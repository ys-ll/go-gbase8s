// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"testing"
)

// ────────────────────────────────────────────────────────────────────────────
// handleNegativeDigits
// ────────────────────────────────────────────────────────────────────────────

func TestHandleNegativeDigits_AllZero(t *testing.T) {
	out := handleNegativeDigits([]byte{0, 0, 0})
	for i, v := range out {
		if v != 0 {
			t.Errorf("index %d: got %d, want 0", i, v)
		}
	}
}

func TestHandleNegativeDigits_SingleNonZero(t *testing.T) {
	// carry=100, digits[0]=25 → out[0] = 100-25 = 75
	out := handleNegativeDigits([]byte{25})
	if out[0] != 75 {
		t.Errorf("got %d, want 75", out[0])
	}
}

func TestHandleNegativeDigits_MultipleBytes(t *testing.T) {
	// [50, 0, 25]:
	//   i=2: carry=100, d=25 → out[2]=75, carry=99
	//   i=1: carry=99,  d=0  → out[1]=99, carry=99
	//   i=0: carry=99,  d=50 → out[0]=49, carry=99
	out := handleNegativeDigits([]byte{50, 0, 25})
	want := []byte{49, 99, 75}
	for i, w := range want {
		if out[i] != w {
			t.Errorf("index %d: got %d, want %d", i, out[i], w)
		}
	}
}

func TestHandleNegativeDigits_TrailingZerosPreserved(t *testing.T) {
	// trailing zeros with carry=100: all remain 0
	out := handleNegativeDigits([]byte{1, 0, 0})
	// i=2: carry=100, d=0 → skip (continue)
	// i=1: carry=100, d=0 → skip (continue)
	// i=0: carry=100, d=1 → out[0]=99, carry=99
	if out[0] != 99 {
		t.Errorf("out[0]: got %d, want 99", out[0])
	}
	if out[1] != 0 || out[2] != 0 {
		t.Errorf("trailing zeros should remain 0: out=%v", out)
	}
}

func TestHandleNegativeDigits_DoesNotMutateInput(t *testing.T) {
	in := []byte{10, 20, 30}
	orig := []byte{10, 20, 30}
	handleNegativeDigits(in)
	for i, v := range in {
		if v != orig[i] {
			t.Errorf("input mutated at index %d: got %d, want %d", i, v, orig[i])
		}
	}
}

// ────────────────────────────────────────────────────────────────────────────
// GetDecimalLength
// ────────────────────────────────────────────────────────────────────────────

func TestGetDecimalLength(t *testing.T) {
	tests := []struct {
		collength     int
		wantLen       int
		wantPrecision int
		wantScale     int
	}{
		// scale even: len = (precision+3)/2
		{0x0A00, 6, 10, 0}, // precision=10, scale=0  → len=(10+3)/2=6? wait: (10+3)/2=6 no, integer division: 13/2=6
		{0x0800, 5, 8, 0},  // precision=8,  scale=0  → (8+3)/2=5
		// scale odd: len = (precision+4)/2
		{0x0A01, 7, 10, 1}, // precision=10, scale=1  → (10+4)/2=7
		{0x0802, 5, 8, 2},  // precision=8,  scale=2  → (8+3)/2=5 (even scale)
		{0x0803, 6, 8, 3},  // precision=8,  scale=3  → (8+4)/2=6 (odd scale)
	}
	for _, tc := range tests {
		t.Run("", func(t *testing.T) {
			l, p, s := GetDecimalLength(tc.collength)
			if s != tc.wantScale {
				t.Errorf("collength=0x%X scale: got %d, want %d", tc.collength, s, tc.wantScale)
			}
			if p != tc.wantPrecision {
				t.Errorf("collength=0x%X precision: got %d, want %d", tc.collength, p, tc.wantPrecision)
			}
			if l != tc.wantLen {
				t.Errorf("collength=0x%X len: got %d, want %d", tc.collength, l, tc.wantLen)
			}
		})
	}
}

// ────────────────────────────────────────────────────────────────────────────
// NewDecimal (binary → decimal)
// ────────────────────────────────────────────────────────────────────────────

func TestNewDecimal_NullWhenTooShort(t *testing.T) {
	d := NewDecimal([]byte{})
	if d.Pos != signNull {
		t.Errorf("empty slice: expected signNull, got %d", d.Pos)
	}
}

func TestNewDecimal_NullWhenAllZero(t *testing.T) {
	d := NewDecimal([]byte{0x00, 0x00})
	if d.Pos != signNull {
		t.Errorf("all-zero: expected signNull, got %d", d.Pos)
	}
}

func TestNewDecimal_PositiveZero(t *testing.T) {
	// expByte = 0x80|0x40 = 0xC0 (sign=1, exp=64-64=0), digit=0x00
	d := NewDecimal([]byte{0xC0, 0x00})
	if d.Pos != signPositive {
		t.Errorf("expected positive, got %d", d.Pos)
	}
	if d.Ndgts != 0 {
		t.Errorf("expected Ndgts=0 for zero value, got %d", d.Ndgts)
	}
	if d.ToString() != "0" {
		t.Errorf("expected '0', got %q", d.ToString())
	}
}

func TestNewDecimal_PositiveInteger(t *testing.T) {
	// Build: value=1  → digits=[01], exp=1
	// expByte = (1+64)|0x80 = 0xC1, digit=0x01
	d := NewDecimal([]byte{0xC1, 0x01})
	if d.Pos != signPositive {
		t.Errorf("expected positive")
	}
	s := d.ToString()
	if s != "1" {
		t.Errorf("expected '1', got %q", s)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// NewDecimalByStr
// ────────────────────────────────────────────────────────────────────────────

func TestNewDecimalByStr_EmptyString_Null(t *testing.T) {
	d := NewDecimalByStr("")
	if d.Pos != signNull {
		t.Errorf("empty string: expected signNull, got %d", d.Pos)
	}
}

func TestNewDecimalByStr_NullKeyword(t *testing.T) {
	for _, s := range []string{"null", "NULL", "Null"} {
		d := NewDecimalByStr(s)
		if d.Pos != signNull {
			t.Errorf("%q: expected signNull, got %d", s, d.Pos)
		}
	}
}

func TestNewDecimalByStr_Zero(t *testing.T) {
	for _, s := range []string{"0", "0.0", "00.00", "+0"} {
		d := NewDecimalByStr(s)
		if d.ToString() != "0" {
			t.Errorf("%q: expected '0', got %q", s, d.ToString())
		}
	}
}

func TestNewDecimalByStr_PositiveInteger(t *testing.T) {
	cases := []struct{ input, want string }{
		{"1", "1"},
		{"42", "42"},
		{"100", "100"},
		{"999999", "999999"},
	}
	for _, tc := range cases {
		d := NewDecimalByStr(tc.input)
		if d.Pos != signPositive {
			t.Errorf("%q: expected positive", tc.input)
		}
		if got := d.ToString(); got != tc.want {
			t.Errorf("%q: ToString()=%q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestNewDecimalByStr_NegativeInteger(t *testing.T) {
	cases := []struct{ input, want string }{
		{"-1", "-1"},
		{"-42", "-42"},
		{"-100", "-100"},
	}
	for _, tc := range cases {
		d := NewDecimalByStr(tc.input)
		if d.Pos != signNegative {
			t.Errorf("%q: expected negative", tc.input)
		}
		if got := d.ToString(); got != tc.want {
			t.Errorf("%q: ToString()=%q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestNewDecimalByStr_DecimalFraction(t *testing.T) {
	cases := []struct{ input, want string }{
		{"3.14", "3.14"},
		{"0.5", "0.5"},
		{"0.001", "0.001"},
		{"-0.75", "-0.75"},
		{"123.456", "123.456"},
	}
	for _, tc := range cases {
		d := NewDecimalByStr(tc.input)
		if got := d.ToString(); got != tc.want {
			t.Errorf("NewDecimalByStr(%q).ToString()=%q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestNewDecimalByStr_LeadingTrailingZeros(t *testing.T) {
	cases := []struct{ input, want string }{
		{"00123", "123"},
		{"1.500", "1.5"},
		{"007.070", "7.07"},
	}
	for _, tc := range cases {
		d := NewDecimalByStr(tc.input)
		if got := d.ToString(); got != tc.want {
			t.Errorf("NewDecimalByStr(%q).ToString()=%q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestNewDecimalByStr_PlusSign(t *testing.T) {
	d := NewDecimalByStr("+42")
	if d.Pos != signPositive {
		t.Errorf("expected positive for '+42'")
	}
	if got := d.ToString(); got != "42" {
		t.Errorf("ToString()=%q, want '42'", got)
	}
}

func TestNewDecimalByStr_WhitespaceTrimmed(t *testing.T) {
	d := NewDecimalByStr("  3.14  ")
	if got := d.ToString(); got != "3.14" {
		t.Errorf("ToString()=%q, want '3.14'", got)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// decimal.ToString
// ────────────────────────────────────────────────────────────────────────────

func TestToString_Null(t *testing.T) {
	d := &decimal{Pos: signNull}
	if got := d.ToString(); got != "" {
		t.Errorf("null decimal: ToString()=%q, want ''", got)
	}
}

func TestToString_ZeroNdgts(t *testing.T) {
	d := &decimal{Pos: signPositive, Ndgts: 0}
	if got := d.ToString(); got != "0" {
		t.Errorf("Ndgts=0: ToString()=%q, want '0'", got)
	}
}

func TestToString_RoundTrip(t *testing.T) {
	cases := []string{
		"0", "1", "-1", "42", "-42",
		"3.14", "-3.14", "0.001", "1000000",
		"123.456", "-0.5", "99999999",
	}
	for _, tc := range cases {
		d := NewDecimalByStr(tc)
		got := d.ToString()
		d2 := NewDecimalByStr(got)
		if d2.ToString() != got {
			t.Errorf("round-trip %q → %q → %q (not stable)", tc, got, d2.ToString())
		}
	}
}

func TestToString_IntegerNoFrac(t *testing.T) {
	// Exp > Ndgts: trailing zeros in integer part
	d := &decimal{
		Pos:    signPositive,
		Exp:    2,
		Ndgts:  1,
		Digits: []byte{10}, // "10" in base-100 → "1000"
	}
	got := d.ToString()
	if got != "1000" {
		t.Errorf("got %q, want '1000'", got)
	}
}

func TestToString_FracOnly(t *testing.T) {
	// Exp <= 0: entire digit string is fractional
	d := &decimal{
		Pos:    signPositive,
		Exp:    0,
		Ndgts:  1,
		Digits: []byte{5}, // "05" → "0.05"
	}
	got := d.ToString()
	if got != "0.05" {
		t.Errorf("got %q, want '0.05'", got)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// decimal.ToByte
// ────────────────────────────────────────────────────────────────────────────

func TestToByte_Nil(t *testing.T) {
	var d *decimal
	n, b := d.ToByte()
	if n != 2 || b[0] != 0x00 || b[1] != 0x00 {
		t.Errorf("nil ToByte: got n=%d bytes=%v", n, b)
	}
}

func TestToByte_Null(t *testing.T) {
	d := &decimal{Pos: signNull}
	n, b := d.ToByte()
	if n != 2 || b[0] != 0x00 || b[1] != 0x00 {
		t.Errorf("null ToByte: got n=%d bytes=%v", n, b)
	}
}

func TestToByte_ZeroValue(t *testing.T) {
	d := &decimal{Pos: signPositive, Ndgts: 0}
	n, b := d.ToByte()
	if n != 2 {
		t.Errorf("zero ToByte n: got %d, want 2", n)
	}
	if b[0] != byte(decExpBias|decSignBit) {
		t.Errorf("zero ToByte expByte: got 0x%X, want 0x%X", b[0], decExpBias|decSignBit)
	}
}

func TestToByte_RoundTrip_Positive(t *testing.T) {
	cases := []string{"1", "42", "3.14", "100", "0.001", "999"}
	for _, s := range cases {
		orig := NewDecimalByStr(s)
		_, b := orig.ToByte()
		recovered := NewDecimal(b)
		if recovered.ToString() != orig.ToString() {
			t.Errorf("ToByte round-trip %q: got %q, want %q",
				s, recovered.ToString(), orig.ToString())
		}
	}
}

func TestToByte_RoundTrip_Negative(t *testing.T) {
	cases := []string{"-1", "-42", "-3.14", "-100", "-0.5"}
	for _, s := range cases {
		orig := NewDecimalByStr(s)
		_, b := orig.ToByte()
		recovered := NewDecimal(b)
		if recovered.ToString() != orig.ToString() {
			t.Errorf("ToByte round-trip %q: got %q, want %q",
				s, recovered.ToString(), orig.ToString())
		}
	}
}

func TestToByte_LengthMatchesNdgts(t *testing.T) {
	d := NewDecimalByStr("12345")
	n, b := d.ToByte()
	if int(n) != len(b) {
		t.Errorf("ToByte: returned n=%d but len(b)=%d", n, len(b))
	}
}

// ────────────────────────────────────────────────────────────────────────────
// decimal.ToPrec
// ────────────────────────────────────────────────────────────────────────────

func TestToPrec_Nil(t *testing.T) {
	var d *decimal
	prec, scale := d.ToPrec()
	if prec != 0 || scale != 0 {
		t.Errorf("nil ToPrec: got prec=%d scale=%d, want 0 0", prec, scale)
	}
}

func TestToPrec_Null(t *testing.T) {
	d := &decimal{Pos: signNull}
	prec, scale := d.ToPrec()
	if prec != 0 || scale != 0 {
		t.Errorf("null ToPrec: got prec=%d scale=%d, want 0 0", prec, scale)
	}
}

func TestToPrec_ZeroNdgts(t *testing.T) {
	d := &decimal{Pos: signPositive, Ndgts: 0}
	prec, scale := d.ToPrec()
	if prec != 0 || scale != 0 {
		t.Errorf("Ndgts=0 ToPrec: got prec=%d scale=%d, want 0 0", prec, scale)
	}
}

func TestToPrec_IntegerValue(t *testing.T) {
	d := NewDecimalByStr("42")
	prec, scale := d.ToPrec()
	if prec <= 0 {
		t.Errorf("42: prec should be > 0, got %d", prec)
	}
	if scale < 0 {
		t.Errorf("42: scale should be >= 0, got %d", scale)
	}
}

func TestToPrec_FractionalValue(t *testing.T) {
	d := NewDecimalByStr("3.14")
	prec, scale := d.ToPrec()
	if scale <= 0 {
		t.Errorf("3.14: scale should be > 0, got %d", scale)
	}
	if prec < scale {
		t.Errorf("3.14: prec(%d) should be >= scale(%d)", prec, scale)
	}
}

func TestToPrec_MaxPrecCapped(t *testing.T) {
	// Very large value — prec must never exceed 32
	d := NewDecimalByStr("12345678901234567890123456789012") // 32 digits
	prec, _ := d.ToPrec()
	if prec > 32 {
		t.Errorf("prec should be capped at 32, got %d", prec)
	}
}

func TestToPrec_ScaleNeverNegative(t *testing.T) {
	// Integer with trailing zeros → scale must be clamped to 0
	d := NewDecimalByStr("100")
	_, scale := d.ToPrec()
	if scale < 0 {
		t.Errorf("100: scale should be >= 0, got %d", scale)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// min (local helper)
// ────────────────────────────────────────────────────────────────────────────

func TestMin_Decimal(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{1, 2, 1}, {2, 1, 1}, {0, 0, 0},
		{-1, 0, -1}, {100, 50, 50},
	}
	for _, tc := range cases {
		if got := min(tc.a, tc.b); got != tc.want {
			t.Errorf("min(%d,%d)=%d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
