// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package bidir

import (
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
)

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

// =====================
// NewEof
// =====================

func TestNewEof(t *testing.T) {
	tests := []struct {
		name           string
		expectedSQType constants.SQLCommandType
		expectNil      bool
	}{
		{
			name:           "正常构造，SQType 应为 SQ_EOT",
			expectedSQType: constants.SQ_EOT,
			expectNil:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := NewEof()

			if tt.expectNil && e != nil {
				t.Errorf("期望返回 nil，但得到非 nil")
				return
			}
			if !tt.expectNil && e == nil {
				t.Errorf("期望返回非 nil，但得到 nil")
				return
			}
			if e.SQType != tt.expectedSQType {
				t.Errorf("SQType 不匹配：期望 %v，实际 %v", tt.expectedSQType, e.SQType)
			}
		})
	}
}

// =====================
// DecodeMsg
// =====================

func TestDecodeMsg(t *testing.T) {
	tests := []struct {
		name         string
		conn         transport.Transport
		expectedName string
		expectErr    bool
		expectNil    bool
	}{
		{
			name:         "正常 conn，返回正确 Name",
			conn:         &mockTransport{},
			expectedName: constants.SQ_EOT.String(),
			expectErr:    false,
			expectNil:    false,
		},
		{
			name:         "conn 为 nil，实现未使用 conn 应正常返回",
			conn:         nil,
			expectedName: constants.SQ_EOT.String(),
			expectErr:    false,
			expectNil:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := NewEof()

			res, err := e.DecodeMsg(tt.conn)

			if tt.expectErr && err == nil {
				t.Errorf("期望返回 error，但 err 为 nil")
				return
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望 error，但得到：%v", err)
				return
			}
			if tt.expectNil && res != nil {
				t.Errorf("期望返回 nil，但得到非 nil")
				return
			}
			if !tt.expectNil && res == nil {
				t.Errorf("期望返回非 nil，但得到 nil")
				return
			}
			if res.Name != tt.expectedName {
				t.Errorf("Name 不匹配：期望 %q，实际 %q", tt.expectedName, res.Name)
			}
		})
	}
}
