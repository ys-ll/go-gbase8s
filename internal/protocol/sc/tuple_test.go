// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package sc

import (
	"encoding/binary"
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewTupleResp(t *testing.T) {
	resp := NewTupleResp()
	if resp == nil {
		t.Fatal("expected non-nil tupleResponse")
	}

	if resp.sqType != constants.SQ_TUPLE {
		t.Fatalf("expected sqType %d, got %d", constants.SQ_TUPLE, resp.sqType)
	}
}

func TestTupleResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name       string
		readNFunc  func(n int) ([]byte, error)
		expectErr  bool
		warnCode   uint16
		tupleLen   uint32
		fieldsData []byte
	}{
		{
			name: "read header error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read header failed")
			},
			expectErr: true,
		},
		{
			name: "tuple length exceeds limit",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 6)

						binary.BigEndian.PutUint16(buf[0:2], 1)
						binary.BigEndian.PutUint32(buf[2:6], 101*1024*1024)

						return buf, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read fields data error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 6)

						binary.BigEndian.PutUint16(buf[0:2], 2)
						binary.BigEndian.PutUint32(buf[2:6], 4)

						return buf, nil
					}

					return nil, errors.New("read fields failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "decode even tuple length success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 6)

						binary.BigEndian.PutUint16(buf[0:2], 10)
						binary.BigEndian.PutUint32(buf[2:6], 4)

						return buf, nil

					case 2:
						if n != 4 {
							t.Fatalf("expected read size 4, got %d", n)
						}

						return []byte{1, 2, 3, 4}, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			warnCode:   10,
			tupleLen:   4,
			fieldsData: []byte{1, 2, 3, 4},
		},
		{
			name: "decode odd tuple length success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 6)

						binary.BigEndian.PutUint16(buf[0:2], 20)
						binary.BigEndian.PutUint32(buf[2:6], 5)

						return buf, nil

					case 2:
						if n != 6 {
							t.Fatalf("expected padded read size 6, got %d", n)
						}

						return []byte{9, 8, 7, 6, 5, 0}, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			warnCode:   20,
			tupleLen:   5,
			fieldsData: []byte{9, 8, 7, 6, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &tupleResponse{}

			result, err := resp.DecodeMsg(conn)

			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if result != nil {
					t.Fatalf("expected nil result, got %+v", result)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("expected non-nil result")
			}

			if result.SqType != constants.SQ_TUPLE {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_TUPLE, result.SqType)
			}

			if result.WarnCode != tt.warnCode {
				t.Fatalf("expected WarnCode %d, got %d", tt.warnCode, result.WarnCode)
			}

			if result.TupleLen != tt.tupleLen {
				t.Fatalf("expected TupleLen %d, got %d", tt.tupleLen, result.TupleLen)
			}

			if len(result.FieldsData) != len(tt.fieldsData) {
				t.Fatalf("expected FieldsData len %d, got %d", len(tt.fieldsData), len(result.FieldsData))
			}

			for i := range tt.fieldsData {
				if result.FieldsData[i] != tt.fieldsData[i] {
					t.Fatalf("unexpected FieldsData at index %d", i)
				}
			}
		})
	}
}

func TestReadFully(t *testing.T) {
	tests := []struct {
		name      string
		n         int
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		expected  []byte
	}{
		{
			name:     "read zero length",
			n:        0,
			expected: []byte{},
		},
		{
			name: "read error",
			n:    4,
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read failed")
			},
			expectErr: true,
		},
		{
			name: "unexpected eof",
			n:    4,
			readNFunc: func(n int) ([]byte, error) {
				return []byte{}, nil
			},
			expectErr: true,
		},
		{
			name: "read success once",
			n:    4,
			readNFunc: func(n int) ([]byte, error) {
				return []byte{1, 2, 3, 4}, nil
			},
			expected: []byte{1, 2, 3, 4},
		},
		{
			name: "read success multiple chunks",
			n:    6,
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						return []byte{1, 2}, nil
					case 2:
						return []byte{3, 4}, nil
					case 3:
						return []byte{5, 6}, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			expected: []byte{1, 2, 3, 4, 5, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			data, err := readFully(conn, tt.n)

			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(data) != len(tt.expected) {
				t.Fatalf("expected data len %d, got %d", len(tt.expected), len(data))
			}

			for i := range tt.expected {
				if data[i] != tt.expected[i] {
					t.Fatalf("unexpected data at index %d", i)
				}
			}
		})
	}
}
