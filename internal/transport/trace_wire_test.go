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
