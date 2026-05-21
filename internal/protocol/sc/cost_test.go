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

func TestNewCostResp(t *testing.T) {
	resp := NewCostResp()
	if resp == nil {
		t.Fatal("expected non-nil costResponse")
	}
}

func TestCostResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		rows      uint32
		rowIO     uint32
	}{
		{
			name: "read data error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read failed")
			},
			expectErr: true,
		},
		{
			name: "decode success",
			readNFunc: func(n int) ([]byte, error) {
				if n != 8 {
					t.Fatalf("expected read size 8, got %d", n)
				}

				buf := make([]byte, 8)

				binary.BigEndian.PutUint32(buf[0:4], 123)
				binary.BigEndian.PutUint32(buf[4:8], 456)

				return buf, nil
			},
			rows:  123,
			rowIO: 456,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &costResponse{}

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

			if result.SqType != constants.SQ_COST {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_COST, result.SqType)
			}

			if result.Rows != tt.rows {
				t.Fatalf("expected Rows %d, got %d", tt.rows, result.Rows)
			}

			if result.RowIO != tt.rowIO {
				t.Fatalf("expected RowIO %d, got %d", tt.rowIO, result.RowIO)
			}
		})
	}
}
