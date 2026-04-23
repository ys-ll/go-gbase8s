// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package gbase8s

import (
	"bytes"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// ────────────────────────────────────────────────────────────────────────────
// Mock net.Conn
// ────────────────────────────────────────────────────────────────────────────

// mockConn is a minimal net.Conn whose Read/Write behaviour is controlled by
// the test.  All lifecycle methods (Close, LocalAddr, …) are no-ops.
type mockConn struct {
	// writeN / writeErr control what Write returns.
	writeN   int
	writeErr error

	// readBuf holds bytes that Read will deliver; readErr is returned after.
	readBuf []byte
	readErr error

	// written captures every slice passed to Write for inspection.
	written []byte
}

func (m *mockConn) Write(b []byte) (int, error) {
	m.written = append(m.written, b...)
	return m.writeN, m.writeErr
}

func (m *mockConn) Read(b []byte) (int, error) {
	n := copy(b, m.readBuf)
	return n, m.readErr
}

func (m *mockConn) Close() error                       { return nil }
func (m *mockConn) LocalAddr() net.Addr                { return nil }
func (m *mockConn) RemoteAddr() net.Addr               { return nil }
func (m *mockConn) SetDeadline(_ time.Time) error      { return nil }
func (m *mockConn) SetReadDeadline(_ time.Time) error  { return nil }
func (m *mockConn) SetWriteDeadline(_ time.Time) error { return nil }

// ────────────────────────────────────────────────────────────────────────────
// Helper: capture stdout (reused from utils_test.go pattern)
// ────────────────────────────────────────────────────────────────────────────

// recordLogger captures every Print call for assertion.
type recordLogger struct {
	entries []string
}

func (r *recordLogger) Print(v ...any) {
	var sb strings.Builder
	for _, item := range v {
		sb.WriteString(strings.TrimSpace(strings.Replace(
			strings.TrimRight(strings.TrimLeft(strings.TrimSpace(
				bytes.NewBufferString("").String()), " "), " "), " ", " ", -1)))
		_ = item // just record the call happened
	}
	r.entries = append(r.entries, sb.String())
}

// ────────────────────────────────────────────────────────────────────────────
// NullLogger
// ────────────────────────────────────────────────────────────────────────────

func TestNullLogger_Print_DoesNotPanic(t *testing.T) {
	nl := &NullLogger{}
	// Must never panic regardless of argument variety.
	nl.Print()
	nl.Print("single string")
	nl.Print("a", "b", "c")
	nl.Print(1, 2.5, true, nil)
	nl.Print([]byte{0x00, 0xFF})
}

func TestNullLogger_ImplementsLoggerInterface(t *testing.T) {
	var _ Logger = &NullLogger{}
}

// ────────────────────────────────────────────────────────────────────────────
// SetLogger
// ────────────────────────────────────────────────────────────────────────────

func TestSetLogger_NilReturnsError(t *testing.T) {
	err := SetLogger(nil)
	if err == nil {
		t.Fatal("SetLogger(nil): expected non-nil error, got nil")
	}
	if !strings.Contains(err.Error(), "nil") {
		t.Errorf("SetLogger(nil): error message should mention 'nil', got %q", err.Error())
	}
}

func TestSetLogger_ValidLogger_ReturnsNilError(t *testing.T) {
	rl := &recordLogger{}
	if err := SetLogger(rl); err != nil {
		t.Fatalf("SetLogger(validLogger): unexpected error: %v", err)
	}
}

func TestSetLogger_ValidLogger_ReplacesDefault(t *testing.T) {
	original := defaultLogger
	t.Cleanup(func() { defaultLogger = original }) // restore after test

	rl := &recordLogger{}
	if err := SetLogger(rl); err != nil {
		t.Fatalf("SetLogger: unexpected error: %v", err)
	}
	if defaultLogger != rl {
		t.Error("SetLogger: defaultLogger was not updated to the supplied logger")
	}
}

func TestSetLogger_NullLogger_AcceptedWithNoError(t *testing.T) {
	original := defaultLogger
	t.Cleanup(func() { defaultLogger = original })

	if err := SetLogger(&NullLogger{}); err != nil {
		t.Errorf("SetLogger(&NullLogger{}): expected nil error, got %v", err)
	}
}

func TestSetLogger_CalledMultipleTimes_LastWins(t *testing.T) {
	original := defaultLogger
	t.Cleanup(func() { defaultLogger = original })

	first := &recordLogger{}
	second := &recordLogger{}

	_ = SetLogger(first)
	_ = SetLogger(second)

	if defaultLogger != second {
		t.Error("SetLogger: expected last call to win, but defaultLogger != second logger")
	}
}

// ────────────────────────────────────────────────────────────────────────────
// LoggingConn.Write
// ────────────────────────────────────────────────────────────────────────────

func TestLoggingConn_Write_DelegatesToInnerConn(t *testing.T) {
	data := []byte("hello gbase8s")
	mc := &mockConn{writeN: len(data)}
	lc := &LoggingConn{Conn: mc}

	n, err := lc.Write(data)
	if err != nil {
		t.Fatalf("Write: unexpected error: %v", err)
	}
	if n != len(data) {
		t.Errorf("Write: returned n=%d, want %d", n, len(data))
	}
	if !bytes.Equal(mc.written, data) {
		t.Errorf("Write: inner conn received %q, want %q", mc.written, data)
	}
}

func TestLoggingConn_Write_PropagatesError(t *testing.T) {
	wantErr := errors.New("write timeout")
	mc := &mockConn{writeN: 0, writeErr: wantErr}
	lc := &LoggingConn{Conn: mc}

	_, err := lc.Write([]byte{0x01})
	if !errors.Is(err, wantErr) {
		t.Errorf("Write: expected error %v, got %v", wantErr, err)
	}
}

func TestLoggingConn_Write_PartialWriteStillPrints(t *testing.T) {
	// n > 0 even with an error → trace should still be emitted (stdout).
	// We just verify no panic and the correct n/err are forwarded.
	wantErr := errors.New("partial write")
	data := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	mc := &mockConn{writeN: 2, writeErr: wantErr}
	lc := &LoggingConn{Conn: mc}

	n, err := lc.Write(data)
	if n != 2 {
		t.Errorf("Write partial: expected n=2, got %d", n)
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("Write partial: expected error %v, got %v", wantErr, err)
	}
}

func TestLoggingConn_Write_ZeroBytes_NoTrace(t *testing.T) {
	// When the inner conn reports n=0, the trace block must be skipped
	// (no fmt.Printf / printHexDump calls that could panic on empty data).
	mc := &mockConn{writeN: 0}
	lc := &LoggingConn{Conn: mc}
	n, err := lc.Write([]byte{0xAB})
	if n != 0 {
		t.Errorf("expected n=0, got %d", n)
	}
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// LoggingConn.Read
// ────────────────────────────────────────────────────────────────────────────

func TestLoggingConn_Read_DelegatesToInnerConn(t *testing.T) {
	payload := []byte{0x01, 0x02, 0x03, 0x04}
	mc := &mockConn{readBuf: payload}
	lc := &LoggingConn{Conn: mc}

	buf := make([]byte, len(payload))
	n, err := lc.Read(buf)
	if err != nil {
		t.Fatalf("Read: unexpected error: %v", err)
	}
	if n != len(payload) {
		t.Errorf("Read: returned n=%d, want %d", n, len(payload))
	}
	if !bytes.Equal(buf[:n], payload) {
		t.Errorf("Read: got %x, want %x", buf[:n], payload)
	}
}

func TestLoggingConn_Read_PropagatesError(t *testing.T) {
	wantErr := errors.New("connection reset")
	mc := &mockConn{readBuf: nil, readErr: wantErr}
	lc := &LoggingConn{Conn: mc}

	buf := make([]byte, 8)
	_, err := lc.Read(buf)
	if !errors.Is(err, wantErr) {
		t.Errorf("Read: expected error %v, got %v", wantErr, err)
	}
}

func TestLoggingConn_Read_PartialRead(t *testing.T) {
	// Inner conn delivers only 3 of 8 requested bytes.
	mc := &mockConn{readBuf: []byte{0xAA, 0xBB, 0xCC}}
	lc := &LoggingConn{Conn: mc}

	buf := make([]byte, 8)
	n, err := lc.Read(buf)
	if err != nil {
		t.Fatalf("Read partial: unexpected error: %v", err)
	}
	if n != 3 {
		t.Errorf("Read partial: expected n=3, got %d", n)
	}
	if !bytes.Equal(buf[:n], []byte{0xAA, 0xBB, 0xCC}) {
		t.Errorf("Read partial: buf content wrong: %x", buf[:n])
	}
}

func TestLoggingConn_Read_ZeroBytes_NoTrace(t *testing.T) {
	// n=0 means the trace block must not execute.
	mc := &mockConn{readBuf: nil}
	lc := &LoggingConn{Conn: mc}

	buf := make([]byte, 8)
	n, err := lc.Read(buf)
	if n != 0 {
		t.Errorf("expected n=0, got %d", n)
	}
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestLoggingConn_Read_LargePayload(t *testing.T) {
	// 256 bytes — triggers two lines in printHexDump; must not panic.
	payload := make([]byte, 256)
	for i := range payload {
		payload[i] = byte(i)
	}
	mc := &mockConn{readBuf: payload}
	lc := &LoggingConn{Conn: mc}

	buf := make([]byte, 256)
	n, err := lc.Read(buf)
	if err != nil {
		t.Fatalf("Read large: unexpected error: %v", err)
	}
	if n != 256 {
		t.Errorf("Read large: expected n=256, got %d", n)
	}
}

func TestNullLogger_Print(t *testing.T) {
	n := &NullLogger{}

	// 捕获 stderr
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// 调用
	n.Print("hello", "world")

	// 关闭写端
	_ = w.Close()

	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)

	// 恢复
	os.Stderr = old

	if buf.Len() != 0 {
		t.Fatalf("expected no output, got: %s", buf.String())
	}
}
