// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"testing"
)

// TestToString 表格驱动测试，覆盖所有类型分支
func TestToString(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  string
	}{
		// string 类型
		{"string normal", "hello", "hello"},
		{"string empty", "", ""},
		{"string special", "a b\nc", "a b\nc"},

		// []byte 类型
		{"[]byte normal", []byte("test"), "test"},
		{"[]byte empty", []byte{}, ""},

		// 有符号整数
		{"int positive", int(123), "123"},
		{"int negative", int(-456), "-456"},
		{"int8", int8(8), "8"},
		{"int16", int16(16), "16"},
		{"int32", int32(32), "32"},
		{"int64", int64(64), "64"},

		// 无符号整数
		{"uint", uint(100), "100"},
		{"uint8", uint8(8), "8"},
		{"uint16", uint16(16), "16"},
		{"uint32", uint32(32), "32"},
		{"uint64", uint64(64), "64"},

		// 浮点数
		{"float32", float32(1.23), "1.230000"},
		{"float64", float64(4.56), "4.560000"},

		// bool
		{"bool true", true, "true"},
		{"bool false", false, "false"},

		// default 分支（任意其他类型）
		{"default struct", struct{ Name string }{"test"}, "{test}"},
		{"default nil", nil, "<nil>"},
		{"default map", map[string]int{"a": 1}, "map[a:1]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToString(tt.input)
			if got != tt.want {
				t.Errorf("ToString() = %q, want %q", got, tt.want)
			}
		})
	}
}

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
			got := CompressWhitespace(tt.input)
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
			got := TruncateAny(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("TruncateAny() = %q, want %q", got, tt.want)
			}
		})
	}
}
