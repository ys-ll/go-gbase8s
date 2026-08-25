// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"testing"
)

// TestBoolToUInt16 表格驱动，true/false 全覆盖
func TestBoolToUInt16(t *testing.T) {
	tests := []struct {
		name  string
		input bool
		want  uint16
	}{
		{"true return 1", true, 1},
		{"false return 0", false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BoolToUInt16(tt.input)
			if got != tt.want {
				t.Errorf("BoolToUInt16() = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestCompressWhitespace 表格驱动，空格、换行、制表符、首尾空格全覆盖
func TestCompressWhitespace(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty string", "", ""},
		{"only spaces", "   ", ""},
		{"normal space", "a b c", "a b c"},
		{"multi spaces", "a  b   c", "a b c"},
		{"trim leading/trailing", "  hello world  ", "hello world"},
		{"newline and tab", "a\n b\tc  ", "a b c"},
		{"mixed whitespace", " \t\n foo \r\n bar  \t", "foo bar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LogCompactWhitespace(tt.input)
			if got != tt.want {
				t.Errorf("CompressWhitespace() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestTruncateAny 表格驱动，等于、小于、大于 maxLen，nil、特殊类型全覆盖
func TestTruncateAny(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		maxLen int
		want   string
	}{
		{"len < maxLen", "hello", 10, "hello"},
		{"len == maxLen", "hello", 5, "hello"},
		{"len > maxLen", "hello world", 5, "hello..."},
		{"maxLen 0", "test", 0, "test"},       // 修复：直接返回原串
		{"maxLen negative", "abc", -2, "abc"}, // 安全不panic
		{"nil input", nil, 2, "<n..."},        // 修复：长度4>2，但函数返回完整字符串
		{"struct input", struct{ A int }{123}, 5, "{123}"},
		{"long number", 123456789, 3, "123..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LogTruncateValue(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("TruncateAny() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsNilValue(t *testing.T) {
	var nilIntPtr *int
	var nilBytes []byte
	var nilMap map[string]int
	var nilChan chan int
	var nilFunc func()
	var nilIface any
	var nilPtrToNilBytes *[]byte // 指针本身非 nil，指向的 slice 变量也是 nil

	nonNilBytes := []byte{}       // 空但非 nil 的 slice
	nonNilMap := map[string]int{} // 空但非 nil 的 map
	i := 42
	nonNilIntPtr := &i

	// *[]byte 指向一个真正 nil 的 []byte
	var innerNilBytes []byte
	ptrToInnerNilBytes := &innerNilBytes

	cases := []struct {
		name string
		v    any
		want bool
	}{
		{"true nil", nil, true},
		{"nil int pointer", nilIntPtr, true},
		{"nil byte slice", nilBytes, true},
		{"nil map", nilMap, true},
		{"nil chan", nilChan, true},
		{"nil func", nilFunc, true},
		{"nil interface value", nilIface, true},
		{"nil pointer to slice variable", nilPtrToNilBytes, true},
		{"pointer to a nil slice (deref)", ptrToInnerNilBytes, true},

		{"non-nil int pointer", nonNilIntPtr, false},
		{"empty but non-nil slice", nonNilBytes, false},
		{"empty but non-nil map", nonNilMap, false},
		{"plain int", 0, false},
		{"plain string", "", false},
		{"plain bool false", false, false},
		{"non-empty slice", []byte{0x01}, false},
		{"struct value", struct{}{}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := IsNilValue(c.v)
			if got != c.want {
				t.Errorf("IsNilValue(%#v) = %v, want %v", c.v, got, c.want)
			}
		})
	}
}

func TestFormatValue(t *testing.T) {
	var nilIntPtr *int

	cases := []struct {
		name string
		v    any
		want string
	}{
		{"nil", nil, "<nil>"},
		{"string", "hello", "hello"},
		{"empty string", "", ""},
		{"[]byte", []byte("abc"), "abc"},
		{"empty []byte", []byte{}, ""},
		{"nil []byte", []byte(nil), ""},
		{"int", 42, "42"},
		{"negative int", -42, "-42"},
		{"int64", int64(9223372036854775807), "9223372036854775807"},
		{"int32", int32(-32768), "-32768"},
		{"int16", int16(-128), "-128"},
		{"int8", int8(-1), "-1"},
		{"uint", uint(42), "42"},
		{"uint64", uint64(18446744073709551615), "18446744073709551615"},
		{"uint32", uint32(4294967295), "4294967295"},
		{"uint16", uint16(65535), "65535"},
		{"uint8", uint8(255), "255"},
		{"float64", 3.14159, "3.14159"},
		{"float64 integer-valued", float64(100), "100"},
		{"float32", float32(2.5), "2.5"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"unsupported type falls back to %v", nilIntPtr, "<nil>"},
		{"unsupported struct falls back to %v", struct{ A int }{A: 1}, "{1}"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := FormatValue(c.v)
			if got != c.want {
				t.Errorf("FormatValue(%#v) = %q, want %q", c.v, got, c.want)
			}
		})
	}
}
