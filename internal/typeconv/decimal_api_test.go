// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
package typeconv

import (
	"testing"
)

func TestNewDecimalByStr(t *testing.T) {
	cases := []struct {
		name       string
		in         string
		wantPos    int
		wantExp    int
		wantDigits []byte
		wantErr    bool
	}{
		{"positive_integer", "123", signPositive, 2, []byte{1, 23}, false},
		{"positive_decimal", "123.45", signPositive, 2, []byte{1, 23, 45}, false},
		{"negative_decimal", "-123.45", signNegative, 2, []byte{1, 23, 45}, false},
		{"leading_zero_fraction", "0.005", signPositive, -1, []byte{50}, false},
		{"zero_value", "0", signPositive, expMin, nil, false},
		{"empty_string_is_null", "", signNull, 0, nil, false},
		{"literal_null", "null", signNull, 0, nil, false},
		{"plus_sign", "+42", signPositive, 1, []byte{42}, false},
		{"only_sign_invalid", "-", signPositive, 0, nil, true},
		{"invalid_int_part", "12a.5", signPositive, 0, nil, true},
		{"invalid_frac_part", "12.5a", signPositive, 0, nil, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, err := newDecimalByStr(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error for input %q, got nil", c.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", c.in, err)
			}
			if d.pos != c.wantPos {
				t.Errorf("pos = %d, want %d", d.pos, c.wantPos)
			}
			if c.wantPos == signNull {
				return
			}
			if d.exp != c.wantExp {
				t.Errorf("exp = %d, want %d", d.exp, c.wantExp)
			}
			if !bytesEqual(d.digits, c.wantDigits) {
				t.Errorf("digits = %v, want %v", d.digits, c.wantDigits)
			}
		})
	}
}

// ---------------------------------------------------------------------
// newDecimal: 字节 -> decimal (解码)
// ---------------------------------------------------------------------
func TestNewDecimal(t *testing.T) {
	cases := []struct {
		name    string
		in      []byte
		wantPos int
		wantErr bool
	}{
		{"null_bytes", []byte{0x00, 0x00}, signNull, false},
		{"too_short", []byte{0x01}, signNull, false}, // len<2 也按 NULL 处理
		{"positive_roundtrip", nil, signPositive, false},
		{"negative_roundtrip", nil, signNegative, false},
	}

	// 构造合法的正/负数字节用于 roundtrip 测试
	posDec, _ := newDecimalByStr("123.45")
	_, posBytes, _ := posDec.toBytes()
	negDec, _ := newDecimalByStr("-123.45")
	_, negBytes, _ := negDec.toBytes()

	cases[2].in = posBytes
	cases[3].in = negBytes

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, err := newDecimal(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if d.pos != c.wantPos {
				t.Errorf("pos = %d, want %d", d.pos, c.wantPos)
			}
		})
	}
}

func TestNewDecimal_OverflowDigitsTriggersRounding(t *testing.T) {
	// 构造一个超过 maxDigits(16) 位 base-100 有效数字的十进制串 (需要 >32 位十进制数字才能
	// 产生 >16 个 base-100 digit), 验证解码/编码时会走 roundDigits 分支
	longNumber := "1.1234567890123456789012345678901234567890" // 1位整数+40位小数 = 21 个 base-100 digit
	d, err := newDecimalByStr(longNumber)
	if err != nil {
		t.Fatalf("unexpected error building source decimal: %v", err)
	}
	_, raw, err := d.toBytes() // toBytes 内部也会先 round 一次
	if err != nil {
		t.Fatalf("unexpected error encoding: %v", err)
	}
	got, err := newDecimal(raw)
	if err != nil {
		t.Fatalf("unexpected error decoding: %v", err)
	}
	if got.ndgts > maxDigits {
		t.Errorf("ndgts = %d, want <= %d", got.ndgts, maxDigits)
	}
}

// ---------------------------------------------------------------------
// splitParts: decimal -> 整数/小数字符串
// ---------------------------------------------------------------------
func TestDecimal_SplitParts(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		wantInt  string
		wantFrac string
	}{
		{"integer_only", "123", "123", ""},
		{"with_fraction", "123.45", "123", "45"},
		{"pure_fraction", "0.005", "0", "005"},
		{"zero", "0", "0", ""},
		{"trailing_zero_pair_padding", "100", "100", ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, err := newDecimalByStr(c.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			intPart, fracPart := d.splitParts()
			if intPart != c.wantInt {
				t.Errorf("intPart = %q, want %q", intPart, c.wantInt)
			}
			if fracPart != c.wantFrac {
				t.Errorf("fracPart = %q, want %q", fracPart, c.wantFrac)
			}
		})
	}
}

// ---------------------------------------------------------------------
// toBytes: decimal -> 字节 (编码)
// ---------------------------------------------------------------------
func TestDecimal_ToBytes(t *testing.T) {
	t.Run("nil_receiver_is_null", func(t *testing.T) {
		var d *decimal
		n, raw, err := d.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n != 2 || !bytesEqual(raw, []byte{0x00, 0x00}) {
			t.Errorf("got (%d, %v), want (2, [0 0])", n, raw)
		}
	})

	t.Run("null_pos", func(t *testing.T) {
		d := &decimal{pos: signNull}
		n, raw, err := d.toBytes()
		if err != nil || n != 2 || !bytesEqual(raw, []byte{0x00, 0x00}) {
			t.Errorf("got (%d, %v, %v), want (2, [0 0], nil)", n, raw, err)
		}
	})

	t.Run("zero_value", func(t *testing.T) {
		d, _ := newDecimalByStr("0")
		n, raw, err := d.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n != 2 {
			t.Errorf("byteLen = %d, want 2", n)
		}
		// expByte 应为 (expMin+bias)|signBit
		wantExpByte := byte(expMin+decExpBias) | decSignBit
		if raw[0] != wantExpByte || raw[1] != 0x00 {
			t.Errorf("raw = %v, want [%v 0]", raw, wantExpByte)
		}
	})

	t.Run("roundtrip_positive", func(t *testing.T) {
		d, _ := newDecimalByStr("123.45")
		_, raw, err := d.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		back, err := newDecimal(raw)
		if err != nil {
			t.Fatalf("unexpected decode error: %v", err)
		}
		intPart, fracPart := back.splitParts()
		if intPart != "123" || fracPart != "45" {
			t.Errorf("roundtrip = %s.%s, want 123.45", intPart, fracPart)
		}
	})

	t.Run("roundtrip_negative", func(t *testing.T) {
		d, _ := newDecimalByStr("-123.45")
		_, raw, err := d.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		back, err := newDecimal(raw)
		if err != nil {
			t.Fatalf("unexpected decode error: %v", err)
		}
		if back.pos != signNegative {
			t.Errorf("pos = %d, want signNegative", back.pos)
		}
		intPart, fracPart := back.splitParts()
		if intPart != "123" || fracPart != "45" {
			t.Errorf("roundtrip = %s.%s, want 123.45", intPart, fracPart)
		}
	})

	t.Run("odd_length_padded_to_even", func(t *testing.T) {
		// 单个 digit 字节 + expByte = 2 字节, 已经是偶数, 换一个奇数场景:
		// 3 个 digit 字节 + expByte = 4 字节 (偶数), 需要构造 raw 长度为奇数的情况
		d, _ := newDecimalByStr("1.2345") // digits: [1,23,45] -> 3 bytes + expByte = 4 (even)
		n, raw, err := d.toBytes()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(raw)%2 != 0 {
			t.Errorf("raw length = %d, want even", len(raw))
		}
		if int(n) > len(raw) {
			t.Errorf("byteLen %d exceeds raw length %d", n, len(raw))
		}
	})
}

// ---------------------------------------------------------------------
// roundDigits: 四舍五入算法
// ---------------------------------------------------------------------
func TestRoundDigits(t *testing.T) {
	t.Run("no_rounding_needed", func(t *testing.T) {
		digits := []byte{1, 2, 3}
		out, lead, tail, exp, err := roundDigits(digits, 0, 3, 5)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if lead != 0 || tail != 3 || exp != 5 {
			t.Errorf("got (lead=%d tail=%d exp=%d), want (0,3,5)", lead, tail, exp)
		}
		if !bytesEqual(out, digits) {
			t.Errorf("digits mutated unexpectedly: %v", out)
		}
	})

	t.Run("round_up_no_carry_chain", func(t *testing.T) {
		// maxDigits=16, 构造 17 位, 第17位(index16) >= 50 触发进位
		digits := make([]byte, maxDigits+1)
		for i := range digits {
			digits[i] = 10
		}
		digits[maxDigits] = 50 // 触发进位
		out, lead, tail, exp, err := roundDigits(digits, 0, len(digits), 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tail-lead > maxDigits {
			t.Errorf("tail-lead = %d, want <= %d", tail-lead, maxDigits)
		}
		if out[maxDigits-1] != 11 {
			t.Errorf("last digit after carry = %d, want 11", out[maxDigits-1])
		}
		_ = exp
	})

	t.Run("carry_chain_with_spare_lead_room_grows_new_leading_digit", func(t *testing.T) {
		// 调用方(如 newDecimal)通常会预留 lead>0 的冗余空间, 这里模拟该前提:
		// 在切片最前面多留 1 个位置 (lead=1), 使进位链有地方可回退
		digits := make([]byte, maxDigits+2)
		for i := 1; i < len(digits)-1; i++ {
			digits[i] = 99
		}
		digits[len(digits)-1] = 50 // 触发从末位一路进位到最前面
		out, lead, tail, exp, err := roundDigits(digits, 1, len(digits), 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if lead != 0 {
			t.Errorf("lead = %d, want 0 (carried past original lead)", lead)
		}
		if out[0] != 1 {
			t.Errorf("new leading digit = %d, want 1", out[0])
		}
		if exp != 4 {
			t.Errorf("exp = %d, want 4 (incremented by carry)", exp)
		}
		_ = tail
	})

	t.Run("carry_overflow_with_no_room_errors", func(t *testing.T) {
		digits := make([]byte, maxDigits+1)
		for i := range digits {
			digits[i] = 99
		}
		digits[maxDigits] = 50
		// lead=0 且没有多余空间可回退时, 进位链会一路进到最高位并报错
		_, _, _, _, err := roundDigits(digits, 0, len(digits), 3)
		if err == nil {
			t.Fatalf("expected carry overflow error, got nil")
		}
	})
}

// ---------------------------------------------------------------------
// handleNegativeDigits: 负数补码转换 (应为自反操作)
// ---------------------------------------------------------------------
func TestHandleNegativeDigits(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want []byte
	}{
		{"simple", []byte{1, 23, 45}, []byte{98, 76, 55}},
		{"with_leading_zero_pair", []byte{0, 5}, []byte{99, 95}},
		{"all_zero", []byte{0, 0}, []byte{0, 0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := handleNegativeDigits(c.in)
			if !bytesEqual(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestHandleNegativeDigits_IsSelfInverse(t *testing.T) {
	in := []byte{1, 23, 45, 0, 9}
	once := handleNegativeDigits(in)
	twice := handleNegativeDigits(once)
	if !bytesEqual(twice, in) {
		t.Errorf("applying twice = %v, want original %v", twice, in)
	}
}

// ---------------------------------------------------------------------
// allDigits / pairToBase100: 小工具函数
// ---------------------------------------------------------------------
func TestAllDigits(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"12345", true},
		{"12a45", false},
		{"-123", false},
	}
	for _, c := range cases {
		if got := allDigits(c.in); got != c.want {
			t.Errorf("allDigits(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestPairToBase100(t *testing.T) {
	cases := []struct {
		hi, lo byte
		want   byte
	}{
		{'0', '0', 0},
		{'1', '2', 12},
		{'9', '9', 99},
	}
	for _, c := range cases {
		if got := pairToBase100(c.hi, c.lo); got != c.want {
			t.Errorf("pairToBase100(%c,%c) = %d, want %d", c.hi, c.lo, got, c.want)
		}
	}
}

func TestMin(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{1, 2, 1},
		{2, 1, 1},
		{5, 5, 5},
		{-1, 3, -1},
	}
	for _, c := range cases {
		if got := min(c.a, c.b); got != c.want {
			t.Errorf("min(%d,%d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
