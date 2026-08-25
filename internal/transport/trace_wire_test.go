// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package transport

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

type mockNetConn struct {
	readData []byte
	readErr  error

	writeN   int
	writeErr error
}

func (m *mockNetConn) Read(b []byte) (n int, err error) {
	if m.readErr != nil {
		return 0, m.readErr
	}

	n = copy(b, m.readData)

	return n, nil
}

func (m *mockNetConn) Write(b []byte) (n int, err error) {
	if m.writeErr != nil {
		return m.writeN, m.writeErr
	}

	if m.writeN > 0 {
		return m.writeN, nil
	}

	return len(b), nil
}

func (m *mockNetConn) Close() error {
	return nil
}

func (m *mockNetConn) LocalAddr() net.Addr {
	return nil
}

func (m *mockNetConn) RemoteAddr() net.Addr {
	return nil
}

func (m *mockNetConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *mockNetConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *mockNetConn) SetWriteDeadline(t time.Time) error {
	return nil
}

func captureOutput(fn func()) string {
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

func TestLoggingConnWrite(t *testing.T) {
	t.Run("success with output", func(t *testing.T) {
		conn := &wireTraceConn{
			Conn: &mockNetConn{},
		}

		output := captureOutput(func() {
			n, err := conn.Write([]byte("hello"))

			if err != nil {
				t.Fatalf("case:lcw unexpected err: %v", err)
			}

			if n != 5 {
				t.Fatalf("case:lcw unexpected n: %d", n)
			}
		})

		if !strings.Contains(output, "[TRACE][SEND]") {
			t.Fatalf("case:lcw unexpected output: %s", output)
		}

		if !strings.Contains(output, "68 65 6c 6c 6f") {
			t.Fatalf("missing hex dump: %s", output)
		}
	})

	t.Run("write error", func(t *testing.T) {
		expected := errors.New("write failed")

		conn := &wireTraceConn{
			Conn: &mockNetConn{
				writeErr: expected,
			},
		}

		n, err := conn.Write([]byte("hello"))

		if !errors.Is(err, expected) {
			t.Fatalf("want %v got %v", expected, err)
		}

		if n != 0 {
			t.Fatalf("case:lcwx unexpected n: %d", n)
		}
	})

	t.Run("partial write still logs", func(t *testing.T) {
		conn := &wireTraceConn{
			Conn: &mockNetConn{
				writeN: 2,
			},
		}

		output := captureOutput(func() {
			n, err := conn.Write([]byte("hello"))

			if err != nil {
				t.Fatalf("case:lcwsl unexpected err: %v", err)
			}

			if n != 2 {
				t.Fatalf("case:lcwsl unexpected n: %d", n)
			}
		})

		if !strings.Contains(output, "[TRACE][SEND]") {
			t.Fatalf("case:lcwsl unexpected output: %s", output)
		}
	})
}

func TestLoggingConnRead(t *testing.T) {
	t.Run("success with output", func(t *testing.T) {
		conn := &wireTraceConn{
			Conn: &mockNetConn{
				readData: []byte("world"),
			},
		}

		buf := make([]byte, 10)

		output := captureOutput(func() {
			n, err := conn.Read(buf)

			if err != nil {
				t.Fatalf("case:tlcr unexpected err: %v", err)
			}

			if n != 5 {
				t.Fatalf("case:tlcr unexpected n: %d", n)
			}
		})

		if !strings.Contains(output, "[TRACE][RECV]") {
			t.Fatalf("case:tlcr unexpected output: %s", output)
		}

		if !strings.Contains(output, "77 6f 72 6c 64") {
			t.Fatalf("tlcr missing hex dump: %s", output)
		}
	})

	t.Run("read error", func(t *testing.T) {
		expected := errors.New("read failed")

		conn := &wireTraceConn{
			Conn: &mockNetConn{
				readErr: expected,
			},
		}

		buf := make([]byte, 10)

		n, err := conn.Read(buf)

		if !errors.Is(err, expected) {
			t.Fatalf("case:tlcre want %v got %v", expected, err)
		}

		if n != 0 {
			t.Fatalf("case:tlcer unexpected n: %d", n)
		}
	})

	t.Run("empty read no output", func(t *testing.T) {
		conn := &wireTraceConn{
			Conn: &mockNetConn{
				readData: []byte{},
			},
		}

		buf := make([]byte, 10)

		output := captureOutput(func() {
			n, err := conn.Read(buf)

			if err != nil {
				t.Fatalf("case:erno unexpected err: %v", err)
			}

			if n != 0 {
				t.Fatalf("case:erno unexpected n: %d", n)
			}
		})

		if strings.Contains(output, "[TRACE][RECV]") {
			t.Fatalf("case:erno unexpected output: %s", output)
		}
	})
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

// TestsqlCommandNameFromBytes 覆盖：nil 数据、长度不足、以及大端字节序解析的正确性。
func TestSqlCommandNameFromBytes(t *testing.T) {
	t.Run("nil data", func(t *testing.T) {
		if got := sqlCommandNameFromBytes(nil); got != "INCOMPLETE SQTYPE" {
			t.Errorf("sqlCommandNameFromBytes(nil) = %q, want %q", got, "INCOMPLETE SQTYPE")
		}
	})

	t.Run("empty but non-nil data", func(t *testing.T) {
		if got := sqlCommandNameFromBytes([]byte{}); got != "INVALID DATA" {
			t.Errorf("sqlCommandNameFromBytes([]byte{}) = %q, want %q", got, "INVALID DATA")
		}
	})

	t.Run("single byte is too short", func(t *testing.T) {
		if got := sqlCommandNameFromBytes([]byte{0x01}); got != "INVALID DATA" {
			t.Errorf("sqlCommandNameFromBytes([0x01]) = %q, want %q", got, "INVALID DATA")
		}
	})

	// 不依赖具体的 SQLCommandType 数值/字符串内容，
	// 只验证"两字节按大端拼成 uint16 后交给 SQLCommandType.String()"这条链路本身是正确的：
	// 把预期值也用同一条转换公式独立算出来，交叉核对函数实现是否真的按大端解析。
	t.Run("big-endian byte parsing matches SQLCommandType.String()", func(t *testing.T) {
		data := []byte{0x00, 0x05} // 任取一个具体字节组合
		want := constants.SQLCommandType(uint16(data[0])<<8 | uint16(data[1])).String()
		got := sqlCommandNameFromBytes(data)
		if got != want {
			t.Errorf("sqlCommandNameFromBytes(%v) = %q, want %q", data, got, want)
		}
	})

	t.Run("extra trailing bytes are ignored", func(t *testing.T) {
		data := []byte{0x00, 0x05, 0xFF, 0xFF}
		want := constants.SQLCommandType(uint16(data[0])<<8 | uint16(data[1])).String()
		got := sqlCommandNameFromBytes(data)
		if got != want {
			t.Errorf("sqlCommandNameFromBytes(%v) = %q, want %q", data, got, want)
		}
	})
}
