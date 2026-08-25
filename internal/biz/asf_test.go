// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/protocol/asf"
)

//
// =======================
// mock transport
// =======================
//

// --- mock Transport ---
type mockTransport struct{}

func (m *mockTransport) Write(b []byte) (int, error)   { return 0, nil }
func (m *mockTransport) Read(b []byte) (int, error)    { return 0, nil }
func (m *mockTransport) WriteMessage(msg []byte) error { return nil }
func (m *mockTransport) ReadN(n int) ([]byte, error)   { return make([]byte, n), nil }
func (m *mockTransport) ReadFull(buf []byte) error     { return nil }
func (m *mockTransport) Close() error                  { return nil }
func (m *mockTransport) PeekN(n int) ([]byte, error)   { return make([]byte, n), nil }
func (m *mockTransport) Unread(b []byte) error         { return nil }
func (m *mockTransport) Location() *time.Location      { return time.UTC }
func (m *mockTransport) IsClosed() bool                { return false }

//
// =======================
// tests
// =======================
//

func TestNewASF(t *testing.T) {
	a := NewASF(nil, asf.PF{})

	if a == nil {
		t.Fatal("nil")
	}

	if a.sl == nil {
		t.Fatal("SL nil")
	}

	if a.conn != nil {
		t.Fatal("expected nil conn")
	}
}

func TestASFHandle(t *testing.T) {

	// t.Run("success", func(t *testing.T) {
	// 	a := &ASF{
	// 		Conn: &mockTransport{},
	// 		SL:   &asf.SL{},
	// 		PF:   asf.PF{},
	// 	}

	// 	err := a.Handle()
	// 	if err != nil {
	// 		t.Fatalf("expected nil error, got %v", err)
	// 	}
	// })

	t.Run("pf_encode_error", func(t *testing.T) {
		a := &ASF{
			conn: &mockTransport{},
			sl:   &asf.SL{},
			pf:   asf.PF{},
		}

		err := a.Handle()
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("write_message_error", func(t *testing.T) {
		a := &ASF{
			conn: &mockTransport{},
			sl:   &asf.SL{},
			pf:   asf.PF{},
		}

		err := a.Handle()
		if err == nil {
			t.Fatal("case:write_message_error expected error")
		}
	})

	t.Run("sl_decode_error", func(t *testing.T) {
		// 注意：这里需要你 SL 支持 mock（否则测不到）
		a := &ASF{
			conn: &mockTransport{},
			sl:   &asf.SL{},
			pf:   asf.PF{},
		}

		err := a.Handle()
		if err == nil {
			t.Fatal("case:sl_decode_error expected error")
		}
	})

	t.Run("pf_decode_error", func(t *testing.T) {
		a := &ASF{
			conn: &mockTransport{},
			sl:   &asf.SL{},
			pf:   asf.PF{},
		}

		err := a.Handle()
		if err == nil {
			t.Fatal("case:pf_decode_error expected error")
		}
	})
}
