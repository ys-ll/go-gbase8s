// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package sc

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

type mockTransport struct {
	readNFunc func(n int) ([]byte, error)
}

func (m *mockTransport) Write(b []byte) (int, error)   { return len(b), nil }
func (m *mockTransport) Read(b []byte) (int, error)    { return 0, nil }
func (m *mockTransport) WriteMessage(msg []byte) error { return nil }

// func (m *mockTransport) ReadN(n int) ([]byte, error)   { return make([]byte, n), nil }
func (m *mockTransport) ReadFull(buf []byte) error   { return nil }
func (m *mockTransport) Close() error                { return nil }
func (m *mockTransport) PeekN(n int) ([]byte, error) { return make([]byte, n), nil }
func (m *mockTransport) Unread(b []byte) error       { return nil }
func (m *mockTransport) ReadN(n int) ([]byte, error) {
	return m.readNFunc(n)
}
func (m *mockTransport) Location() *time.Location { return time.UTC }
func (m *mockTransport) IsClosed() bool           { return false }

func TestNewBlobResp(t *testing.T) {
	resp := NewBlobResp()
	if resp == nil {
		t.Fatal("expected non-nil blobResponse")
	}
}

func TestBlobResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name        string
		readNFunc   func(n int) ([]byte, error)
		expected    []byte
		expectErr   bool
		expectedNil bool
	}{
		{
			name: "read length error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read length failed")
			},
			expectErr:   true,
			expectedNil: true,
		},
		{
			name: "empty data",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 2)
				binary.BigEndian.PutUint16(buf, 0)
				return buf, nil
			},
			expected: []byte{},
		},
		{
			name: "even length success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 4)
						return buf, nil
					}

					if n != 4 {
						t.Fatalf("expected read size 4, got %d", n)
					}

					return []byte{1, 2, 3, 4}, nil
				}
			}(),
			expected: []byte{1, 2, 3, 4},
		},
		{
			name: "odd length success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 3)
						return buf, nil
					}

					if n != 4 {
						t.Fatalf("expected padded read size 4, got %d", n)
					}

					return []byte{9, 8, 7, 0}, nil
				}
			}(),
			expected: []byte{9, 8, 7},
		},
		{
			name: "read data error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 4)
						return buf, nil
					}

					return nil, errors.New("read data failed")
				}
			}(),
			expectErr:   true,
			expectedNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &blobResponse{}

			data, err := resp.DecodeMsg(conn)

			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if tt.expectedNil && data != nil {
					t.Fatalf("expected nil data, got %v", data)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(data) != len(tt.expected) {
				t.Fatalf("expected len %d, got %d", len(tt.expected), len(data))
			}

			for i := range tt.expected {
				if data[i] != tt.expected[i] {
					t.Fatalf("unexpected data at index %d", i)
				}
			}
		})
	}
}
