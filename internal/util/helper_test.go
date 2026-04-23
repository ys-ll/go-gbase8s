// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package util

import (
	"testing"
)

// --- ToString ---

func TestToString_String(t *testing.T) {
	if got := ToString("hello"); got != "hello" {
		t.Errorf("got %q, want hello", got)
	}
}

func TestToString_Bytes(t *testing.T) {
	if got := ToString([]byte("abc")); got != "abc" {
		t.Errorf("got %q, want abc", got)
	}
}

func TestToString_Int(t *testing.T) {
	if got := ToString(int(42)); got != "42" {
		t.Errorf("got %q, want 42", got)
	}
}

func TestToString_Int8(t *testing.T) {
	if got := ToString(int8(8)); got != "8" {
		t.Errorf("got %q, want 8", got)
	}
}

func TestToString_Int16(t *testing.T) {
	if got := ToString(int16(16)); got != "16" {
		t.Errorf("got %q, want 16", got)
	}
}

func TestToString_Int32(t *testing.T) {
	if got := ToString(int32(32)); got != "32" {
		t.Errorf("got %q, want 32", got)
	}
}

func TestToString_Int64(t *testing.T) {
	if got := ToString(int64(64)); got != "64" {
		t.Errorf("got %q, want 64", got)
	}
}

func TestToString_Uint(t *testing.T) {
	if got := ToString(uint(1)); got != "1" {
		t.Errorf("got %q, want 1", got)
	}
}

func TestToString_Uint8(t *testing.T) {
	if got := ToString(uint8(8)); got != "8" {
		t.Errorf("got %q, want 8", got)
	}
}

func TestToString_Uint16(t *testing.T) {
	if got := ToString(uint16(16)); got != "16" {
		t.Errorf("got %q, want 16", got)
	}
}

func TestToString_Uint32(t *testing.T) {
	if got := ToString(uint32(32)); got != "32" {
		t.Errorf("got %q, want 32", got)
	}
}

func TestToString_Uint64(t *testing.T) {
	if got := ToString(uint64(64)); got != "64" {
		t.Errorf("got %q, want 64", got)
	}
}

func TestToString_Float32(t *testing.T) {
	got := ToString(float32(1.5))
	if got == "" {
		t.Error("got empty string for float32")
	}
}

func TestToString_Float64(t *testing.T) {
	got := ToString(float64(3.14))
	if got == "" {
		t.Error("got empty string for float64")
	}
}

func TestToString_BoolTrue(t *testing.T) {
	if got := ToString(true); got != "true" {
		t.Errorf("got %q, want true", got)
	}
}

func TestToString_BoolFalse(t *testing.T) {
	if got := ToString(false); got != "false" {
		t.Errorf("got %q, want false", got)
	}
}

func TestToString_Default(t *testing.T) {
	// 走 default 分支
	got := ToString(struct{ X int }{X: 1})
	if got == "" {
		t.Error("got empty string for default case")
	}
}

// --- BoolToUInt16 ---

func TestBoolToUInt16_True(t *testing.T) {
	if got := BoolToUInt16(true); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestBoolToUInt16_False(t *testing.T) {
	if got := BoolToUInt16(false); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

// --- CompressWhitespace ---

func TestCompressWhitespace_Leading(t *testing.T) {
	if got := CompressWhitespace("  hello"); got != "hello" {
		t.Errorf("got %q", got)
	}
}

func TestCompressWhitespace_Trailing(t *testing.T) {
	if got := CompressWhitespace("hello  "); got != "hello" {
		t.Errorf("got %q", got)
	}
}

func TestCompressWhitespace_Internal(t *testing.T) {
	if got := CompressWhitespace("hello   world"); got != "hello world" {
		t.Errorf("got %q", got)
	}
}

func TestCompressWhitespace_Tabs(t *testing.T) {
	if got := CompressWhitespace("hello\t\tworld"); got != "hello world" {
		t.Errorf("got %q", got)
	}
}

func TestCompressWhitespace_Newlines(t *testing.T) {
	if got := CompressWhitespace("hello\n\nworld"); got != "hello world" {
		t.Errorf("got %q", got)
	}
}

func TestCompressWhitespace_Empty(t *testing.T) {
	if got := CompressWhitespace(""); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestCompressWhitespace_OnlySpaces(t *testing.T) {
	if got := CompressWhitespace("   "); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestCompressWhitespace_NoChange(t *testing.T) {
	if got := CompressWhitespace("hello world"); got != "hello world" {
		t.Errorf("got %q", got)
	}
}

// --- TruncateAny ---

func TestTruncateAny_ShortString(t *testing.T) {
	if got := TruncateAny("hi", 10); got != "hi" {
		t.Errorf("got %q, want hi", got)
	}
}

func TestTruncateAny_ExactLength(t *testing.T) {
	if got := TruncateAny("hello", 5); got != "hello" {
		t.Errorf("got %q, want hello", got)
	}
}

func TestTruncateAny_Truncated(t *testing.T) {
	if got := TruncateAny("hello world", 5); got != "hello..." {
		t.Errorf("got %q, want hello...", got)
	}
}

func TestTruncateAny_Int(t *testing.T) {
	got := TruncateAny(12345, 3)
	if got != "123..." {
		t.Errorf("got %q, want 123...", got)
	}
}

func TestTruncateAny_Zero(t *testing.T) {
	got := TruncateAny("abc", 0)
	if got != "..." {
		t.Errorf("got %q, want ...", got)
	}
}

func TestTruncateAny_NilValue(t *testing.T) {
	got := TruncateAny(nil, 10)
	if got == "" {
		t.Error("got empty string for nil")
	}
}
