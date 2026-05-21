// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(fn func()) string {
	old := os.Stdout

	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)

	return buf.String()
}

func TestReadBool(t *testing.T) {
	tests := []struct {
		input     string
		wantValue bool
		wantValid bool
	}{
		{"1", true, true},
		{"true", true, true},
		{"TRUE", true, true},
		{"True", true, true},

		{"0", false, true},
		{"false", false, true},
		{"FALSE", false, true},
		{"False", false, true},

		{"", false, false},
		{"abc", false, false},
		{"yes", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			gotValue, gotValid := readBool(tt.input)

			if gotValue != tt.wantValue {
				t.Fatalf("value: want %v got %v", tt.wantValue, gotValue)
			}

			if gotValid != tt.wantValid {
				t.Fatalf("valid: want %v got %v", tt.wantValid, gotValid)
			}
		})
	}
}

func TestPrintHexDump(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		output := captureStdout(func() {
			printHexDump(nil)
		})

		if !strings.Contains(output, "(empty)") {
			t.Fatalf("unexpected output: %q", output)
		}
	})

	t.Run("single line", func(t *testing.T) {
		data := []byte("hello")

		output := captureStdout(func() {
			printHexDump(data)
		})

		if !strings.Contains(output, "68 65 6c 6c 6f") {
			t.Fatalf("missing hex output: %q", output)
		}

		if !strings.Contains(output, "hello") {
			t.Fatalf("missing ascii output: %q", output)
		}
	})

	t.Run("multiple lines", func(t *testing.T) {
		data := []byte("abcdefghijklmnopqrstuvwxyz123456")

		output := captureStdout(func() {
			printHexDump(data)
		})

		if !strings.Contains(output, "0000") {
			t.Fatalf("missing first offset: %q", output)
		}

		if !strings.Contains(output, "0010") {
			t.Fatalf("missing second offset: %q", output)
		}
	})

	t.Run("non printable chars", func(t *testing.T) {
		data := []byte{0x01, 0x02, 0x03, 'A', 'B'}

		output := captureStdout(func() {
			printHexDump(data)
		})

		if !strings.Contains(output, "...AB") {
			t.Fatalf("unexpected ascii rendering: %q", output)
		}
	})
}

func TestMin(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{
			name: "a less than b",
			a:    1,
			b:    2,
			want: 1,
		},
		{
			name: "a greater than b",
			a:    3,
			b:    2,
			want: 2,
		},
		{
			name: "a equals b",
			a:    5,
			b:    5,
			want: 5,
		},
		{
			name: "negative numbers",
			a:    -1,
			b:    -2,
			want: -2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := min(tt.a, tt.b)

			if got != tt.want {
				t.Fatalf("want %d got %d", tt.want, got)
			}
		})
	}
}
