// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package sc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

func TestNewFproutineResp(t *testing.T) {
	resp := NewFproutineResp()
	if resp == nil {
		t.Fatal("expected non-nil fproutineResponse")
	}
}

func TestFproutineResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		validate  func(t *testing.T, resp *protocol.FproutineResponse)
	}{
		{
			name: "read field count error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read field count failed")
			},
			expectErr: true,
		},
		{
			name: "read field type error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					if callCount == 1 {
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil
					}

					return nil, errors.New("read field type failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "read attr error",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, constants.SQLINT)
						return buf, nil
					}

					return nil, errors.New("read attr failed")
				}
			}(),
			expectErr: true,
		},
		{
			name: "decode sqlint success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, constants.SQLINT)
						return buf, nil

					case 3:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint16(buf[0:2], 10)
						binary.BigEndian.PutUint16(buf[2:4], 20)
						return buf, nil

					case 4:
						buf := make([]byte, 4)
						binary.BigEndian.PutUint32(buf, 123)
						return buf, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			validate: func(t *testing.T, resp *protocol.FproutineResponse) {
				if len(resp.Valuser) != 1 {
					t.Fatalf("expected 1 value, got %d", len(resp.Valuser))
				}

				pv := resp.Valuser[0]

				if pv.SqType != constants.SQLINT {
					t.Fatalf("expected SqType %d, got %d", constants.SQLINT, pv.SqType)
				}

				if pv.Indicator != 10 {
					t.Fatalf("expected Indicator 10, got %d", pv.Indicator)
				}

				if pv.Precision != 20 {
					t.Fatalf("expected Precision 20, got %d", pv.Precision)
				}

				if pv.Value.(int) != 123 {
					t.Fatalf("expected Value 123, got %v", pv.Value)
				}
			},
		},
		{
			name: "decode sqlint8 success",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, constants.SQLINT8)
						return buf, nil

					case 3:
						buf := make([]byte, 4)
						return buf, nil

					case 4:
						buf := make([]byte, 8)
						binary.BigEndian.PutUint64(buf, 9999)
						return buf, nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			validate: func(t *testing.T, resp *protocol.FproutineResponse) {
				pv := resp.Valuser[0]

				if pv.Value.(int) != 9999 {
					t.Fatalf("expected Value 9999, got %v", pv.Value)
				}
			},
		},
		{
			name: "unsupported type",
			readNFunc: func() func(int) ([]byte, error) {
				callCount := 0

				return func(n int) ([]byte, error) {
					callCount++

					switch callCount {
					case 1:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 1)
						return buf, nil

					case 2:
						buf := make([]byte, 2)
						binary.BigEndian.PutUint16(buf, 5555)
						return buf, nil

					case 3:
						var b bytes.Buffer
						_ = binary.Write(&b, binary.BigEndian, uint16(1))
						b.WriteString("o")
						return b.Bytes(), nil

					case 4:
						var b bytes.Buffer
						_ = binary.Write(&b, binary.BigEndian, uint16(1))
						b.WriteString("t")
						return b.Bytes(), nil

					case 5:
						return make([]byte, 4), nil
					}

					return nil, errors.New("unexpected")
				}
			}(),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &fproutineResponse{}

			result, err := resp.DecodeMsg(conn)

			if tt.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("expected non-nil result")
			}

			if result.SqType != constants.SQ_FPROUTINE {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_FPROUTINE, result.SqType)
			}

			if tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}

// 字段值读取失败时不能吞掉 err：nil slice 上传给 binary.BigEndian.Uint32 会 panic。
func TestFproutineDecodeMsgFieldValueReadError(t *testing.T) {
	calls := 0
	conn := &mockTransport{readNFunc: func(n int) ([]byte, error) {
		calls++
		switch calls {
		case 1: // fieldCnt
			b := make([]byte, 2)
			binary.BigEndian.PutUint16(b, 1)
			return b, nil
		case 2: // field type
			b := make([]byte, 2)
			binary.BigEndian.PutUint16(b, constants.SQLINT)
			return b, nil
		case 3: // indicator + precision
			return make([]byte, 4), nil
		default: // field value: 模拟连接中断
			return nil, errors.New("short read")
		}
	}}

	if _, err := NewFproutineResp().DecodeMsg(conn); err == nil {
		t.Fatal("expected error when field value read fails")
	}
}
