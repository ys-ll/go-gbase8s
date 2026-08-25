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

func TestNewInsertDoneResp(t *testing.T) {
	resp := NewInsertDoneResp()
	if resp == nil {
		t.Fatal("expected non-nil insertDoneResponse")
	}
}

func TestInsertDoneResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name        string
		readNFunc   func(n int) ([]byte, error)
		expectErr   bool
		serialID    int64
		refSerialID uint64
	}{
		{
			name: "read response error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read failed")
			},
			expectErr: true,
		},
		{
			name: "decode positive serial id",
			readNFunc: func(n int) ([]byte, error) {
				if n != 18 {
					t.Fatalf("expected read size 18, got %d", n)
				}

				buf := make([]byte, 18)

				// sign = 1
				binary.BigEndian.PutUint16(buf[0:2], 1)

				// low
				binary.BigEndian.PutUint32(buf[2:6], 100)

				// high
				binary.BigEndian.PutUint32(buf[6:10], 0)

				// ref serial id
				binary.BigEndian.PutUint64(buf[10:18], 999)

				return buf, nil
			},
			serialID:    100,
			refSerialID: 999,
		},
		{
			name: "decode negative serial id",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 18)

				// sign != 1
				binary.BigEndian.PutUint16(buf[0:2], 0xFFFF)

				// low
				binary.BigEndian.PutUint32(buf[2:6], 123)

				// high
				binary.BigEndian.PutUint32(buf[6:10], 0)

				// ref serial id
				binary.BigEndian.PutUint64(buf[10:18], 456)

				return buf, nil
			},
			serialID:    -123,
			refSerialID: 456,
		},
		{
			name: "decode large int64 value",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 18)

				binary.BigEndian.PutUint16(buf[0:2], 1)

				// low 32bit
				binary.BigEndian.PutUint32(buf[2:6], 0xFFFFFFFF)

				// high 32bit
				binary.BigEndian.PutUint32(buf[6:10], 1)

				binary.BigEndian.PutUint64(buf[10:18], 8888)

				return buf, nil
			},
			serialID:    int64((uint64(1) << 32) | uint64(0xFFFFFFFF)),
			refSerialID: 8888,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &insertDoneResponse{}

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

			if result.SqType != constants.SQ_INSERTDONE {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_INSERTDONE, result.SqType)
			}

			if result.SerialID != tt.serialID {
				t.Fatalf("expected SerialID %d, got %d", tt.serialID, result.SerialID)
			}

			if result.RefSerialID != tt.refSerialID {
				t.Fatalf("expected RefSerialID %d, got %d", tt.refSerialID, result.RefSerialID)
			}
		})
	}
}
