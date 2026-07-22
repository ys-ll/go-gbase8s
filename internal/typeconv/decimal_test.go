// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"bytes"
	"testing"
)

func TestNewDecimalNull(t *testing.T) {
	tests := [][]byte{
		nil,
		{},
		{0},
		{0, 0},
	}

	for _, tt := range tests {
		d := NewDecimal(tt)

		if d.Pos != signNull {
			t.Fatalf("dnn expected signNull got=%d", d.Pos)
		}
	}
}

func TestNewDecimalPositive(t *testing.T) {
	src := []byte{
		byte(decExpBias+1) | decSignBit,
		12,
		33,
	}

	d := NewDecimal(src)

	if d.Pos != signPositive {
		t.Fatalf("pp expected positive")
	}

	if d.Exp != 1 {
		t.Fatalf("pp expected exp=1 got=%d", d.Exp)
	}

	if d.Ndgts != 2 {
		t.Fatalf("pp expected ndgts=2 got=%d", d.Ndgts)
	}

	if d.ToString() != "12.33" {
		t.Fatalf("pp unexpected string=%s", d.ToString())
	}
}

func TestNewDecimalNegative(t *testing.T) {
	origin := &decimal{
		Pos:    signNegative,
		Exp:    1,
		Ndgts:  2,
		Digits: []byte{12, 31},
	}

	_, raw := origin.ToByte()

	d := NewDecimal(raw)

	if d.Pos != signNegative {
		t.Fatalf("ng expected negative")
	}

	if d.ToString() != "-12.31" {
		t.Fatalf("ng unexpected=%s", d.ToString())
	}
}

func TestNewDecimalLeadingTrailingZero(t *testing.T) {
	src := []byte{
		byte(decExpBias+2) | decSignBit,
		0,
		12,
		34,
		0,
	}

	d := NewDecimal(src)

	if d.Exp != 1 {
		t.Fatalf("tz unexpected exp=%d", d.Exp)
	}

	if d.Ndgts != 2 {
		t.Fatalf("tz unexpected ndgts=%d", d.Ndgts)
	}
}

func TestNewDecimalByStrNull(t *testing.T) {
	tests := []string{
		"",
		" ",
		"null",
		"NULL",
	}

	for _, tt := range tests {
		d := NewDecimalByStr(tt)

		if d.Pos != signNull {
			t.Fatalf("expected signNull")
		}
	}
}

func TestNewDecimalByStrZero(t *testing.T) {
	d := NewDecimalByStr("0")

	if d.Pos != signPositive {
		t.Fatalf("bsz unexpected sign")
	}

	if d.ToString() != "0" {
		t.Fatalf("bsz unexpected=%s", d.ToString())
	}
}

func TestNewDecimalByStrPositive(t *testing.T) {
	d := NewDecimalByStr("1234")

	if d.Pos != signPositive {
		t.Fatalf("spp unexpected sign")
	}

	if d.Exp != 2 {
		t.Fatalf("spp unexpected exp=%d", d.Exp)
	}

	if d.ToString() != "1234" {
		t.Fatalf("spp unexpected=%s", d.ToString())
	}
}

func TestNewDecimalByStrNegative(t *testing.T) {
	d := NewDecimalByStr("-1234")

	if d.Pos != signNegative {
		t.Fatalf("sn unexpected sign")
	}

	if d.ToString() != "-1234" {
		t.Fatalf("sn unexpected=%s", d.ToString())
	}
}

func TestNewDecimalByStrFraction(t *testing.T) {
	d := NewDecimalByStr("12.34")

	if d.ToString() != "12.34" {
		t.Fatalf("sf unexpected=%s", d.ToString())
	}
}

func TestNewDecimalByStrFractionPad(t *testing.T) {
	d := NewDecimalByStr("1.2")

	if d.ToString() != "1.2" {
		t.Fatalf("sp unexpected=%s", d.ToString())
	}
}

func TestDecimalToStringNull(t *testing.T) {
	d := &decimal{
		Pos: signNull,
	}

	if d.ToString() != "" {
		t.Fatalf("snull expected empty")
	}
}

func TestDecimalToStringZero(t *testing.T) {
	d := &decimal{
		Pos: signPositive,
	}

	if d.ToString() != "0" {
		t.Fatalf("szero unexpected=%s", d.ToString())
	}
}

func TestDecimalToStringInteger(t *testing.T) {
	d := &decimal{
		Pos:    signPositive,
		Exp:    2,
		Ndgts:  2,
		Digits: []byte{12, 34},
	}

	if d.ToString() != "1234" {
		t.Fatalf("sint unexpected=%s", d.ToString())
	}
}

func TestDecimalToStringFraction(t *testing.T) {
	d := &decimal{
		Pos:    signPositive,
		Exp:    1,
		Ndgts:  2,
		Digits: []byte{12, 34},
	}

	if d.ToString() != "12.34" {
		t.Fatalf("sfrac unexpected=%s", d.ToString())
	}
}

func TestDecimalToStringSmallFraction(t *testing.T) {
	d := &decimal{
		Pos:    signPositive,
		Exp:    0,
		Ndgts:  2,
		Digits: []byte{12, 34},
	}

	if d.ToString() != "0.1234" {
		t.Fatalf("frac unexpected=%s", d.ToString())
	}
}

func TestDecimalToStringNegative(t *testing.T) {
	d := &decimal{
		Pos:    signNegative,
		Exp:    1,
		Ndgts:  2,
		Digits: []byte{12, 21},
	}

	if d.ToString() != "-12.21" {
		t.Fatalf("neg unexpected=%s", d.ToString())
	}
}

func TestDecimalToByteNull(t *testing.T) {
	var d *decimal

	n, out := d.ToByte()

	if n != 2 {
		t.Fatalf("null unexpected len=%d", n)
	}

	if !bytes.Equal(out, []byte{0, 0}) {
		t.Fatalf("unll unexpected bytes=%v", out)
	}
}

func TestDecimalToByteZero(t *testing.T) {
	d := &decimal{
		Pos: signPositive,
	}

	n, out := d.ToByte()

	if n != 2 {
		t.Fatalf("zero unexpected len=%d", n)
	}

	want := []byte{
		byte(decExpBias | decSignBit),
		0,
	}

	if !bytes.Equal(out, want) {
		t.Fatalf("zero unexpected=%v", out)
	}
}

func TestDecimalToBytePositive(t *testing.T) {
	d := &decimal{
		Pos:    signPositive,
		Exp:    1,
		Ndgts:  2,
		Digits: []byte{12, 34},
	}

	n, out := d.ToByte()

	if n != 3 {
		t.Fatalf("unexpected len=%d", n)
	}

	decoded := NewDecimal(out)

	if decoded.ToString() != "12.34" {
		t.Fatalf("unexpected=%s", decoded.ToString())
	}
}

func TestDecimalToByteNegative(t *testing.T) {
	d := &decimal{
		Pos:    signNegative,
		Exp:    1,
		Ndgts:  2,
		Digits: []byte{12, 11},
	}

	_, out := d.ToByte()

	decoded := NewDecimal(out)

	if decoded.ToString() != "-12.11" {
		t.Fatalf("unexpected=%s", decoded.ToString())
	}
}

func TestDecimalToPrec(t *testing.T) {
	tests := []struct {
		name      string
		d         *decimal
		wantPrec  int
		wantScale int
	}{
		{
			name: "normal",
			d: &decimal{
				Pos:    signPositive,
				Exp:    2,
				Ndgts:  3,
				Digits: []byte{12, 34, 56},
			},
			wantPrec:  6,
			wantScale: 2,
		},
		{
			name: "last digit trailing zero",
			d: &decimal{
				Pos:    signPositive,
				Exp:    1,
				Ndgts:  2,
				Digits: []byte{12, 30},
			},
			wantPrec:  3,
			wantScale: 1,
		},
		{
			name: "first leading zero",
			d: &decimal{
				Pos:    signPositive,
				Exp:    1,
				Ndgts:  2,
				Digits: []byte{1, 23},
			},
			wantPrec:  3,
			wantScale: 2,
		},
		{
			name: "negative scale",
			d: &decimal{
				Pos:    signPositive,
				Exp:    5,
				Ndgts:  2,
				Digits: []byte{12, 34},
			},
			wantPrec:  10,
			wantScale: 0,
		},
		{
			name: "prec overflow",
			d: &decimal{
				Pos:   signPositive,
				Exp:   20,
				Ndgts: 20,
				Digits: []byte{
					11, 11, 11, 11, 11,
					11, 11, 11, 11, 11,
					11, 11, 11, 11, 11,
					11, 11, 11, 11, 11,
				},
			},
			wantPrec:  32,
			wantScale: 0,
		},
		{
			name: "zero decimal",
			d: &decimal{
				Pos: signPositive,
			},
			wantPrec:  0,
			wantScale: 0,
		},
		{
			name: "null decimal",
			d: &decimal{
				Pos: signNull,
			},
			wantPrec:  0,
			wantScale: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prec, scale := tt.d.ToPrec()

			if prec != tt.wantPrec {
				t.Fatalf(
					"prec want=%d got=%d",
					tt.wantPrec,
					prec,
				)
			}

			if scale != tt.wantScale {
				t.Fatalf(
					"scale want=%d got=%d",
					tt.wantScale,
					scale,
				)
			}
		})
	}
}

func TestDecimalToByteMaxDigits(t *testing.T) {
	d := &decimal{
		Pos:   signPositive,
		Exp:   20,
		Ndgts: 20,
		Digits: []byte{
			1, 2, 3, 4, 5,
			6, 7, 8, 9, 10,
			11, 12, 13, 14, 15,
			16, 17, 18, 19, 20,
		},
	}

	n, out := d.ToByte()

	if int(n) != 17 {
		t.Fatalf("bmd unexpected len=%d", n)
	}

	if len(out) != 17 {
		t.Fatalf("bmd unexpected out len=%d", len(out))
	}
}

func TestGetDecimalLength(t *testing.T) {
	collength := (10 << 8) | 2

	length, prec, scale := GetDecimalLength(collength)

	if length != 6 {
		t.Fatalf("dlll unexpected len=%d", length)
	}

	if prec != 10 {
		t.Fatalf("dll unexpected prec=%d", prec)
	}

	if scale != 2 {
		t.Fatalf("dll unexpected scale=%d", scale)
	}
}

func TestGetDecimalLengthOddScale(t *testing.T) {
	collength := (11 << 8) | 3

	length, _, _ := GetDecimalLength(collength)

	if length != 7 {
		t.Fatalf("dlo unexpected len=%d", length)
	}
}

func TestHandleNegativeDigits(t *testing.T) {
	in := []byte{12, 34}

	out := handleNegativeDigits(in)

	restore := handleNegativeDigits(out)

	if len(restore) != len(in) {
		t.Fatal("ndd length mismatch")
	}
}

func TestMin(t *testing.T) {
	if min(1, 2) != 1 {
		t.Fatal("m1 unexpected")
	}

	if min(2, 1) != 1 {
		t.Fatal("m2 unexpected")
	}

	if min(5, 5) != 5 {
		t.Fatal("m3 unexpected")
	}
}

func TestDecimalRoundTrip(t *testing.T) {
	values := []string{
		"0",
		"1",
		"-1",
		"12.34",
		"-12.56",
		"99999999",
		"0.001",
		"1234567890.1234",
	}

	for _, v := range values {
		t.Run(v, func(t *testing.T) {
			d1 := NewDecimalByStr(v)

			_, raw := d1.ToByte()

			d2 := NewDecimal(raw)

			if d2.ToString() != d1.ToString() {
				t.Fatalf(
					"roundtrip failed src=%s got=%s",
					d1.ToString(),
					d2.ToString(),
				)
			}
		})
	}
}
