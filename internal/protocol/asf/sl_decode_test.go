// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package asf

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"

	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type mockTransport struct {
	readNFunc func(n int) ([]byte, error)
}

func (m *mockTransport) Write(b []byte) (int, error)   { return 0, nil }
func (m *mockTransport) Read(b []byte) (int, error)    { return 0, nil }
func (m *mockTransport) WriteMessage(msg []byte) error { return nil }
func (m *mockTransport) ReadN(n int) ([]byte, error)   { return m.readNFunc(n) }
func (m *mockTransport) ReadFull(buf []byte) error     { return nil }
func (m *mockTransport) Close() error                  { return nil }
func (m *mockTransport) PeekN(n int) ([]byte, error)   { return make([]byte, n), nil }
func (m *mockTransport) Unread(b []byte) error         { return nil }
func (m *mockTransport) Location() *time.Location      { return time.UTC }
func (m *mockTransport) IsClosed() bool                { return false }

func TestSLDecodeResp(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		validate  func(t *testing.T, resp *SLResponse)
	}{
		{
			name: "read header error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read failed")
			},
			expectErr: true,
		},
		{
			name: "unexpected message type",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 6)

				binary.BigEndian.PutUint16(buf[0:2], 6)
				buf[2] = 99
				buf[3] = 1
				binary.BigEndian.PutUint16(buf[4:6], 2)

				return buf, nil
			},
			expectErr: true,
		},
		{
			name: "success",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 6)

				binary.BigEndian.PutUint16(buf[0:2], 128)
				buf[2] = SLTYPE_CONACC
				buf[3] = 7
				binary.BigEndian.PutUint16(buf[4:6], 999)

				return buf, nil
			},
			validate: func(t *testing.T, resp *SLResponse) {
				if resp.Len != 128 {
					t.Fatalf("expected Len 128, got %d", resp.Len)
				}

				if resp.Type != SLTYPE_CONACC {
					t.Fatalf(
						"expected Type %d, got %d",
						SLTYPE_CONACC,
						resp.Type,
					)
				}

				if resp.Attr != 7 {
					t.Fatalf("expected Attr 7, got %d", resp.Attr)
				}

				if resp.Option != 999 {
					t.Fatalf("expected Option 999, got %d", resp.Option)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &SL{}

			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp, err := s.DecodeResp(conn)

			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				var gerr *util.DriverError
				if !errors.As(err, &gerr) {
					t.Fatalf("expected GbaseError, got %T", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if resp == nil {
				t.Fatal("expected response, got nil")
			}

			if tt.validate != nil {
				tt.validate(t, resp)
			}
		})
	}
}
