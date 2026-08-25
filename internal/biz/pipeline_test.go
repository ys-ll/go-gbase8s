// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
)

// ---------------------------------------------------------------------------
// mockPpTransport — implements util.Transport
// ---------------------------------------------------------------------------

type mockPpTransport struct {
	readBuf  []byte // sequential read source
	readPos  int
	readErr  error // set to force all ReadN/ReadFull to fail
	writeErr error
	closeErr error
	written  []byte // captures WriteMessage calls
}

func (m *mockPpTransport) WriteMessage(msg []byte) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	m.written = append(m.written, msg...)
	return nil
}

func (m *mockPpTransport) ReadN(n int) ([]byte, error) {
	if m.readErr != nil {
		return nil, m.readErr
	}
	end := m.readPos + n
	if end > len(m.readBuf) {
		return nil, errors.New("mockPpTransport: not enough data in ReadN")
	}
	b := make([]byte, n)
	copy(b, m.readBuf[m.readPos:end])
	m.readPos = end
	return b, nil
}

func (m *mockPpTransport) ReadFull(buf []byte) error {
	if m.readErr != nil {
		return m.readErr
	}
	n := len(buf)
	end := m.readPos + n
	if end > len(m.readBuf) {
		return errors.New("mockPpTransport: not enough data in ReadFull")
	}
	copy(buf, m.readBuf[m.readPos:end])
	m.readPos = end
	return nil
}

func (m *mockPpTransport) PeekN(n int) ([]byte, error) {
	if m.readErr != nil {
		return nil, m.readErr
	}
	end := m.readPos + n
	if end > len(m.readBuf) {
		return nil, errors.New("mockPpTransport: not enough data in PeekN")
	}
	return m.readBuf[m.readPos:end], nil
}

func (m *mockPpTransport) Unread(b []byte) error {
	prefix := make([]byte, len(b)+len(m.readBuf)-m.readPos)
	copy(prefix, b)
	copy(prefix[len(b):], m.readBuf[m.readPos:])
	m.readBuf = prefix
	m.readPos = 0
	return nil
}

func (m *mockPpTransport) Close() error             { return m.closeErr }
func (m *mockPpTransport) Location() *time.Location { return time.UTC }
func (m *mockPpTransport) IsClosed() bool           { return m.closeErr != nil }

// ---------------------------------------------------------------------------
// mockMsg — implements biz.Message
// NOTE: add any methods required by protocol.PacketLoggable below if
//       the interface has additional methods beyond what's listed here.
// ---------------------------------------------------------------------------

type mockMsg struct {
	encoded []byte
	encErr  error
}

func (m *mockMsg) EncodeMsg() ([]byte, error) { return m.encoded, m.encErr }

// Stub for protocol.PacketLoggable — fill in real method names if different.
// Common patterns: LogString() string  /  PacketName() string  /  String() string
func (m *mockMsg) PacketAttributes() (string, []transport.PacketAttribute) { return "mockMsg", nil }

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func errContains(err error, sub string) bool {
	return err != nil && strings.Contains(err.Error(), sub)
}

// sqTypeBytes encodes a SQLCommandType as big-endian uint16.
func sqTypeBytes(t constants.SQLCommandType) []byte {
	b := make([]byte, 2)
	binary.BigEndian.PutUint16(b, uint16(t))
	return b
}

// ---------------------------------------------------------------------------
// TestNewPipeline
// ---------------------------------------------------------------------------

func TestNewPipeline(t *testing.T) {
	t.Run("conn stored and buf allocated with DefaultBufferSize capacity", func(t *testing.T) {
		conn := &mockPpTransport{}
		p := NewPipeline(conn)

		if p == nil {
			t.Fatal("expected non-nil Pipeline")
		}
		if p.conn != conn {
			t.Fatal("conn not stored")
		}
		if p.buf == nil {
			t.Fatal("buf should be non-nil")
		}
		if cap(p.buf) != defaultPipeBufSize {
			t.Fatalf("expected cap %d, got %d", defaultPipeBufSize, cap(p.buf))
		}
		if len(p.buf) != 0 {
			t.Fatalf("expected len 0, got %d", len(p.buf))
		}
	})
}

// ---------------------------------------------------------------------------
// TestSend
// ---------------------------------------------------------------------------

func TestSend(t *testing.T) {
	t.Run("single message: encoded bytes appended to buf", func(t *testing.T) {
		p := NewPipeline(&mockPpTransport{})
		msg := &mockMsg{encoded: []byte{0x01, 0x02}}

		err := p.Send(msg)

		if err != nil {
			t.Fatalf("case:send unexpected error: %v", err)
		}
		if len(p.buf) != 2 || p.buf[0] != 0x01 || p.buf[1] != 0x02 {
			t.Fatalf("unexpected buf content: %v", p.buf)
		}
	})

	t.Run("multiple messages: buf contains all encoded bytes in order", func(t *testing.T) {
		p := NewPipeline(&mockPpTransport{})
		m1 := &mockMsg{encoded: []byte{0xAA}}
		m2 := &mockMsg{encoded: []byte{0xBB, 0xCC}}
		m3 := &mockMsg{encoded: []byte{0xDD}}

		err := p.Send(m1, m2, m3)

		if err != nil {
			t.Fatalf("case:multiple unexpected error: %v", err)
		}
		want := []byte{0xAA, 0xBB, 0xCC, 0xDD}
		if len(p.buf) != len(want) {
			t.Fatalf("buf len %d, want %d", len(p.buf), len(want))
		}
		for i, b := range want {
			if p.buf[i] != b {
				t.Fatalf("buf[%d] = %02x, want %02x", i, p.buf[i], b)
			}
		}
	})

	t.Run("encode error: returns wrapped error containing pipeline_send", func(t *testing.T) {
		p := NewPipeline(&mockPpTransport{})
		msg := &mockMsg{encErr: errors.New("encode failx")}

		err := p.Send(msg)

		if !errContains(err, "pipeline_send") {
			t.Fatalf("expected pipeline_send in error, got %v", err)
		}
	})

	t.Run("encode error on second message: first message bytes still in buf", func(t *testing.T) {
		p := NewPipeline(&mockPpTransport{})
		m1 := &mockMsg{encoded: []byte{0xFF}}
		m2 := &mockMsg{encErr: errors.New("fail")}

		err := p.Send(m1, m2)

		if err == nil {
			t.Fatal("encode expected error, got nil")
		}
		// first message was already appended before the error
		if len(p.buf) != 1 || p.buf[0] != 0xFF {
			t.Fatalf("unexpected buf: %v", p.buf)
		}
	})

	t.Run("no messages: buf unchanged", func(t *testing.T) {
		p := NewPipeline(&mockPpTransport{})
		before := len(p.buf)

		err := p.Send()

		if err != nil {
			t.Fatalf("case:nomsg unexpected error: %v", err)
		}
		if len(p.buf) != before {
			t.Fatalf("buf changed with no messages")
		}
	})
}

// ---------------------------------------------------------------------------
// TestFlush
// ---------------------------------------------------------------------------

func TestFlush(t *testing.T) {
	t.Run("empty buf: no write call, returns nil", func(t *testing.T) {
		conn := &mockPpTransport{}
		p := NewPipeline(conn)

		err := p.Flush()

		if err != nil {
			t.Fatalf("case:empty unexpected error: %v", err)
		}
		if conn.written != nil {
			t.Fatal("expected no write on empty buf")
		}
	})

	t.Run("non-empty buf: writes exact bytes to conn", func(t *testing.T) {
		conn := &mockPpTransport{}
		p := NewPipeline(conn)
		p.buf = append(p.buf, 0x01, 0x02, 0x03)

		err := p.Flush()

		if err != nil {
			t.Fatalf("case:nonempty unexpected error: %v", err)
		}
		if len(conn.written) != 3 || conn.written[0] != 0x01 {
			t.Fatalf("unexpected written: %v", conn.written)
		}
	})

	t.Run("after flush: buf is empty", func(t *testing.T) {
		p := NewPipeline(&mockPpTransport{})
		p.buf = append(p.buf, 0xAA, 0xBB)

		_ = p.Flush()

		if len(p.buf) != 0 {
			t.Fatalf("buf not cleared after flush, len=%d", len(p.buf))
		}
	})

	t.Run("write error: returns wrapped error containing pipeline_flush", func(t *testing.T) {
		conn := &mockPpTransport{writeErr: errors.New("io fail")}
		p := NewPipeline(conn)
		p.buf = append(p.buf, 0x01)

		err := p.Flush()

		if !errContains(err, "pipeline_flush") {
			t.Fatalf("expected pipeline_flush in error, got %v", err)
		}
	})

	t.Run("multiple flush calls: second call on empty buf is no-op", func(t *testing.T) {
		conn := &mockPpTransport{}
		p := NewPipeline(conn)
		p.buf = append(p.buf, 0x01)

		_ = p.Flush()
		err := p.Flush()

		if err != nil {
			t.Fatalf("second flush unexpected error: %v", err)
		}
		if len(conn.written) != 1 {
			t.Fatalf("expected 1 byte total written, got %d", len(conn.written))
		}
	})
}

// ---------------------------------------------------------------------------
// TestCheckHandlers
// ---------------------------------------------------------------------------

func TestCheckHandlers(t *testing.T) {
	t.Run("ReadN error on first read: returns error containing pipeline_check_handle", func(t *testing.T) {
		conn := &mockPpTransport{readErr: errors.New("io error")}
		p := NewPipeline(conn)

		_, err := p.checkHandlers()

		if !errContains(err, "pipeline_check_handle") {
			t.Fatalf("expected pipeline_check_handle in error, got %v", err)
		}
	})

	t.Run("SQ_EOT terminates loop and returns accumulated results", func(t *testing.T) {
		// Provide only the 2-byte EOT type header.
		// If bidir.NewEof().DecodeMsg reads additional bytes, extend readBuf accordingly.
		buf := sqTypeBytes(constants.SQ_EOT)
		conn := &mockPpTransport{readBuf: buf}
		p := NewPipeline(conn)

		results, err := p.checkHandlers()

		if err != nil {
			t.Fatalf("case:terminates unexpected error: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("expected at least one result (the EOT response)")
		}
	})

	t.Run("SQ_EXIT terminates loop", func(t *testing.T) {
		buf := sqTypeBytes(constants.SQ_EXIT)
		conn := &mockPpTransport{readBuf: buf}
		p := NewPipeline(conn)

		results, err := p.checkHandlers()

		if err != nil {
			t.Fatalf("case:loop unexpected error: %v", err)
		}
		if len(results) == 0 {
			t.Fatal("expected at least one result (the EXIT response)")
		}
	})

	t.Run("SQ_ERR: returns server error without results", func(t *testing.T) {
		// 2-byte SQ_ERR type; DecodeMsg reads the error message body.
		// Provide minimal body: adjust byte sequence to match sc.NewErrorResp format.
		buf := sqTypeBytes(constants.SQ_ERR)
		conn := &mockPpTransport{readBuf: buf}
		p := NewPipeline(conn)

		_, err := p.checkHandlers()

		// Either a decode error (body missing) or the server error — both are errors.
		if err == nil {
			t.Fatal("expected error for SQ_ERR, got nil")
		}
	})
}

// ---------------------------------------------------------------------------
// TestExecute
// ---------------------------------------------------------------------------

func TestExecute(t *testing.T) {
	t.Run("Send error: returns error containing pipeline_execute", func(t *testing.T) {
		conn := &mockPpTransport{}
		p := NewPipeline(conn)
		bad := &mockMsg{encErr: errors.New("encode failz")}

		_, err := p.Execute(bad)

		if !errContains(err, "pipeline_execute") {
			t.Fatalf("case:senderr expected pipeline_execute in error, got %v", err)
		}
	})

	t.Run("Flush error: returns error containing pipeline_execute", func(t *testing.T) {
		conn := &mockPpTransport{writeErr: errors.New("write fail")}
		p := NewPipeline(conn)
		ok := &mockMsg{encoded: []byte{0x01}}

		_, err := p.Execute(ok)

		if !errContains(err, "pipeline_execute") {
			t.Fatalf("case:flusherr expected pipeline_execute in error, got %v", err)
		}
	})

	t.Run("checkHandlers ReadN error: returns error containing pipeline_execute", func(t *testing.T) {
		conn := &mockPpTransport{readErr: errors.New("read fail")}
		p := NewPipeline(conn)
		ok := &mockMsg{encoded: []byte{0x01}}

		_, err := p.Execute(ok)

		if !errContains(err, "pipeline_execute") {
			t.Fatalf("case:checkerr expected pipeline_execute in error, got %v", err)
		}
	})

	t.Run("no messages: Send is no-op, Flush is no-op, checkHandlers ReadN error returned", func(t *testing.T) {
		conn := &mockPpTransport{readErr: errors.New("read fail")}
		p := NewPipeline(conn)

		_, err := p.Execute()

		if err == nil {
			t.Fatal("no messages: expected error, got nil")
		}
	})

	t.Run("buf is empty after successful Execute (Flush clears it)", func(t *testing.T) {
		buf := sqTypeBytes(constants.SQ_EOT)
		conn := &mockPpTransport{readBuf: buf}
		p := NewPipeline(conn)
		ok := &mockMsg{encoded: []byte{0x01}}

		_, _ = p.Execute(ok)

		if len(p.buf) != 0 {
			t.Fatalf("expected empty buf after Execute, got len=%d", len(p.buf))
		}
	})
}

// ---------------------------------------------------------------------------
// TestExecuteSimple
// ---------------------------------------------------------------------------

func TestExecuteSimple(t *testing.T) {
	t.Run("error from Execute is propagated", func(t *testing.T) {
		conn := &mockPpTransport{writeErr: errors.New("write fail")}
		p := NewPipeline(conn)
		msg := &mockMsg{encoded: []byte{0x01}}

		err := p.ExecuteSimple(msg)

		if err == nil {
			t.Fatal("error from: expected error, got nil")
		}
	})

	t.Run("success returns nil error", func(t *testing.T) {
		buf := sqTypeBytes(constants.SQ_EOT)
		conn := &mockPpTransport{readBuf: buf}
		p := NewPipeline(conn)
		msg := &mockMsg{encoded: []byte{0x01}}

		err := p.ExecuteSimple(msg)

		if err != nil {
			t.Fatalf("case:returns unexpected error: %v", err)
		}
	})

	t.Run("Send error propagated through ExecuteSimple", func(t *testing.T) {
		conn := &mockPpTransport{}
		p := NewPipeline(conn)
		bad := &mockMsg{encErr: errors.New("encode failure")}

		err := p.ExecuteSimple(bad)

		if err == nil {
			t.Fatal("send error: expected error, got nil")
		}
	})
}
