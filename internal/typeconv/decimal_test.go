// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package typeconv

import (
	"testing"
)

// ---------------------------------------------------------------------
// DecodePrecisionCode
// ---------------------------------------------------------------------
func TestDecodePrecisionCode(t *testing.T) {
	cases := []struct {
		name          string
		code          uint16
		wantPrecision int
		wantScale     int
	}{
		{"decimal_10_2", 0x0A02, 10, 2},
		{"zero_code", 0x0000, 0, 0},
		{"max_precision", 0xFF00, 255, 0},
		{"max_scale", 0x00FF, 0, 255},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, s := DecodePrecisionCode(c.code)
			if p != c.wantPrecision || s != c.wantScale {
				t.Errorf("got (%d,%d), want (%d,%d)", p, s, c.wantPrecision, c.wantScale)
			}
		})
	}
}

// ---------------------------------------------------------------------
// DecimalStorageLength
// ---------------------------------------------------------------------
func TestDecimalStorageLength(t *testing.T) {
	cases := []struct {
		name      string
		precision int
		scale     int
		want      int
	}{
		{"decimal_10_2", 10, 2, 6},
		{"decimal_5_0", 5, 0, 4},
		{"decimal_1_1", 1, 1, 2},
		{"decimal_0_0", 0, 0, 1},
		{"decimal_18_4", 18, 4, 10},
		{"decimal_20_6", 20, 6, 11},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DecimalStorageLength(c.precision, c.scale)
			if got != c.want {
				t.Errorf("got %d, want %d", got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------
// DecimalByteLen
// ---------------------------------------------------------------------
func TestDecimalByteLen(t *testing.T) {
	// collength 组合了 precision(高字节) + scale(低字节)
	got := DecimalByteLen(0x0A02) // precision=10, scale=2
	want := DecimalStorageLength(10, 2)
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

// ---------------------------------------------------------------------
// DecimalEncode
// ---------------------------------------------------------------------
func TestDecimalEncode(t *testing.T) {
	t.Run("valid_decimal", func(t *testing.T) {
		n, raw, err := DecimalEncode("123.45")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n <= 0 || len(raw) == 0 {
			t.Errorf("got empty encoding for valid input")
		}
	})

	t.Run("invalid_decimal", func(t *testing.T) {
		_, _, err := DecimalEncode("abc")
		if err == nil {
			t.Fatalf("expected error for invalid input")
		}
	})

	t.Run("null_input", func(t *testing.T) {
		n, raw, err := DecimalEncode("null")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n != 2 || !bytesEqual(raw, []byte{0x00, 0x00}) {
			t.Errorf("got (%d,%v), want (2,[0 0])", n, raw)
		}
	})
}

// ---------------------------------------------------------------------
// DecimalDecode
// ---------------------------------------------------------------------
func TestDecimalDecode(t *testing.T) {
	t.Run("roundtrip_positive", func(t *testing.T) {
		_, raw, _ := DecimalEncode("123.45")
		s, err := DecimalDecode(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s != "123.45" {
			t.Errorf("got %q, want %q", s, "123.45")
		}
	})

	t.Run("roundtrip_negative", func(t *testing.T) {
		_, raw, _ := DecimalEncode("-123.45")
		s, err := DecimalDecode(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s != "-123.45" {
			t.Errorf("got %q, want %q", s, "-123.45")
		}
	})

	t.Run("null_bytes", func(t *testing.T) {
		s, err := DecimalDecode([]byte{0x00, 0x00})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s != "" {
			t.Errorf("got %q, want empty string for NULL", s)
		}
	})

	t.Run("zero_value_no_negative_sign", func(t *testing.T) {
		_, raw, _ := DecimalEncode("0")
		s, err := DecimalDecode(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s != "0" {
			t.Errorf("got %q, want %q (zero must not carry '-')", s, "0")
		}
	})
}

// ---------------------------------------------------------------------
// 辅助函数
// ---------------------------------------------------------------------
func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
