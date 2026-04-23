// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

// ────────────────────────────────────────────────────────────────────────────
// readBool
// ────────────────────────────────────────────────────────────────────────────

func TestReadBool_TrueValues(t *testing.T) {
	trueInputs := []string{"1", "true", "TRUE", "True"}
	for _, input := range trueInputs {
		t.Run(input, func(t *testing.T) {
			value, valid := readBool(input)
			if !valid {
				t.Errorf("readBool(%q): expected valid=true, got false", input)
			}
			if !value {
				t.Errorf("readBool(%q): expected value=true, got false", input)
			}
		})
	}
}

func TestReadBool_FalseValues(t *testing.T) {
	falseInputs := []string{"0", "false", "FALSE", "False"}
	for _, input := range falseInputs {
		t.Run(input, func(t *testing.T) {
			value, valid := readBool(input)
			if !valid {
				t.Errorf("readBool(%q): expected valid=true, got false", input)
			}
			if value {
				t.Errorf("readBool(%q): expected value=false, got true", input)
			}
		})
	}
}

func TestReadBool_InvalidValues(t *testing.T) {
	invalidInputs := []string{"", "yes", "no", "t", "f", "TRUE ", " true", "2", "-1", "on", "off"}
	for _, input := range invalidInputs {
		t.Run(fmt.Sprintf("%q", input), func(t *testing.T) {
			value, valid := readBool(input)
			if valid {
				t.Errorf("readBool(%q): expected valid=false, got true (value=%v)", input, value)
			}
			if value {
				t.Errorf("readBool(%q): expected zero value=false for invalid input, got true", input)
			}
		})
	}
}

// ────────────────────────────────────────────────────────────────────────────
// min
// ────────────────────────────────────────────────────────────────────────────

func TestMin(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{0, 0, 0},
		{1, 2, 1},
		{2, 1, 1},
		{-1, 0, -1},
		{0, -1, -1},
		{-3, -5, -5},
		{100, 100, 100},
		{1<<31 - 1, 0, 0}, // MaxInt32 vs 0
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("min(%d,%d)", tc.a, tc.b), func(t *testing.T) {
			got := min(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("min(%d, %d) = %d; want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// ────────────────────────────────────────────────────────────────────────────
// printHexDump — helper to capture stdout
// ────────────────────────────────────────────────────────────────────────────

func captureStdout(f func()) string {
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestPrintHexDump_Empty(t *testing.T) {
	out := captureStdout(func() { printHexDump([]byte{}) })
	if strings.TrimSpace(out) != "(empty)" {
		t.Errorf("printHexDump([]): expected \"(empty)\", got %q", out)
	}
}

func TestPrintHexDump_SingleByte(t *testing.T) {
	out := captureStdout(func() { printHexDump([]byte{0x41}) }) // 'A'
	if !strings.Contains(out, "41") {
		t.Errorf("expected hex '41' in output, got: %q", out)
	}
	if !strings.Contains(out, "A") {
		t.Errorf("expected printable char 'A' in output, got: %q", out)
	}
	if !strings.Contains(out, "0000") {
		t.Errorf("expected offset '0000' in output, got: %q", out)
	}
}

func TestPrintHexDump_ExactlyOneLine(t *testing.T) {
	// 16 bytes — exactly one full line
	data := []byte("0123456789abcdef")
	out := captureStdout(func() { printHexDump(data) })
	lines := nonEmptyLines(out)
	if len(lines) != 1 {
		t.Errorf("expected 1 output line for 16 bytes, got %d:\n%s", len(lines), out)
	}
	if !strings.Contains(out, "0000") {
		t.Errorf("expected offset 0000, got: %q", out)
	}
}

func TestPrintHexDump_MultipleLines(t *testing.T) {
	// 17 bytes → 2 lines
	data := make([]byte, 17)
	for i := range data {
		data[i] = byte(i)
	}
	out := captureStdout(func() { printHexDump(data) })
	lines := nonEmptyLines(out)
	if len(lines) != 2 {
		t.Errorf("expected 2 output lines for 17 bytes, got %d:\n%s", len(lines), out)
	}
	if !strings.Contains(out, "0010") {
		t.Errorf("expected offset '0010' on second line, got: %q", out)
	}
}

func TestPrintHexDump_NonPrintableChars(t *testing.T) {
	// Non-printable bytes (< 32 or > 126) should appear as '.' in the ASCII section.
	data := []byte{0x00, 0x01, 0x1f, 0x7f}
	out := captureStdout(func() { printHexDump(data) })

	// The ASCII section is separated from the hex dump by "  " (two spaces).
	// Use LastIndex so we skip the spaces embedded in the offset / padding area.
	line := strings.TrimRight(out, "\n")
	idx := strings.LastIndex(line, "  ")
	if idx < 0 {
		t.Fatalf("unexpected output format, no double-space separator found: %q", out)
	}

	asciiPart := strings.TrimSpace(line[idx:])
	want := "...." // all 4 bytes are non-printable
	if asciiPart != want {
		t.Errorf("ASCII section: got %q, want %q\nfull output: %q", asciiPart, want, out)
	}
}

func TestPrintHexDump_MidLineSpacing(t *testing.T) {
	// 16 bytes — the extra space after byte index 7 must be present
	data := bytes.Repeat([]byte{0xAB}, 16)
	out := captureStdout(func() { printHexDump(data) })
	// "ab ab ab ab ab ab ab ab  ab ab ab ab ab ab ab ab"
	// There should be a double-space separating the two groups of 8
	if !strings.Contains(out, "ab ab ab ab ab ab ab ab  ab") {
		t.Errorf("expected mid-line double-space separator, got: %q", out)
	}
}

func TestPrintHexDump_OffsetIncrement(t *testing.T) {
	// 48 bytes → 3 lines with offsets 0000, 0010, 0020
	data := make([]byte, 48)
	out := captureStdout(func() { printHexDump(data) })
	for _, offset := range []string{"0000", "0010", "0020"} {
		if !strings.Contains(out, offset) {
			t.Errorf("expected offset %s in output, got:\n%s", offset, out)
		}
	}
}

// ────────────────────────────────────────────────────────────────────────────
// helpers
// ────────────────────────────────────────────────────────────────────────────

func nonEmptyLines(s string) []string {
	var result []string
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			result = append(result, line)
		}
	}
	return result
}
