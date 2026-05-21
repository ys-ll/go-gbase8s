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

func TestNewErrorResp(t *testing.T) {
	resp := NewErrorResp()
	if resp == nil {
		t.Fatal("expected non-nil errorResponse")
	}
}

func TestErrorResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		errCode   int16
		isamCode  int16
		offset    uint32
		errLen    uint16
		errMsg    string
	}{
		{
			name: "read header error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read header failed")
			},
			expectErr: true,
		},
		{
			name: "read message error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 10)

						binary.BigEndian.PutUint16(buf[0:2], uint16(100))
						binary.BigEndian.PutUint16(buf[2:4], uint16(200))
						binary.BigEndian.PutUint32(buf[4:8], 300)
						binary.BigEndian.PutUint16(buf[8:10], 5)

						return buf, nil
					}

					return nil, errors.New("read message failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "decode even length success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 10)

						binary.BigEndian.PutUint16(buf[0:2], uint16(1))
						binary.BigEndian.PutUint16(buf[2:4], uint16(2))
						binary.BigEndian.PutUint32(buf[4:8], 3)
						binary.BigEndian.PutUint16(buf[8:10], 4)

						return buf, nil

					case 2:
						if n != 4 {
							t.Fatalf("expected message read size 4, got %d", n)
						}

						return []byte("test"), nil
					}

					return nil, errors.New("even unexpected call")
				}
			}(),
			errCode:  1,
			isamCode: 2,
			offset:   3,
			errLen:   4,
			errMsg:   "test",
		},
		{
			name: "decode odd length success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 10)

						binary.BigEndian.PutUint16(buf[0:2], uint16(10))
						binary.BigEndian.PutUint16(buf[2:4], uint16(20))
						binary.BigEndian.PutUint32(buf[4:8], 30)
						binary.BigEndian.PutUint16(buf[8:10], 5)

						return buf, nil

					case 2:
						if n != 6 {
							t.Fatalf("expected padded message read size 6, got %d", n)
						}

						return []byte{'h', 'e', 'l', 'l', 'o', 0}, nil
					}

					return nil, errors.New("odd unexpected call")
				}
			}(),
			errCode:  10,
			isamCode: 20,
			offset:   30,
			errLen:   5,
			errMsg:   "hello",
		},
		{
			name: "decode negative values",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 10)

						binary.BigEndian.PutUint16(buf[0:2], 0xFFFF)
						binary.BigEndian.PutUint16(buf[2:4], 0xFFFE)
						binary.BigEndian.PutUint32(buf[4:8], 99)
						binary.BigEndian.PutUint16(buf[8:10], 3)

						return buf, nil

					case 2:
						return []byte{'e', 'r', 'r', 0}, nil
					}

					return nil, errors.New("negative unexpected call")
				}
			}(),
			errCode:  -1,
			isamCode: -2,
			offset:   99,
			errLen:   3,
			errMsg:   "err",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &errorResponse{}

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

			if result.SqType != constants.SQ_ERR {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_ERR, result.SqType)
			}

			if result.ErrCode != tt.errCode {
				t.Fatalf("expected ErrCode %d, got %d", tt.errCode, result.ErrCode)
			}

			if result.ISAMCode != tt.isamCode {
				t.Fatalf("expected ISAMCode %d, got %d", tt.isamCode, result.ISAMCode)
			}

			if result.Offset != tt.offset {
				t.Fatalf("expected Offset %d, got %d", tt.offset, result.Offset)
			}

			if result.ErrLen != tt.errLen {
				t.Fatalf("expected ErrLen %d, got %d", tt.errLen, result.ErrLen)
			}

			if result.ErrMsg != tt.errMsg {
				t.Fatalf("expected ErrMsg %s, got %s", tt.errMsg, result.ErrMsg)
			}
		})
	}
}
