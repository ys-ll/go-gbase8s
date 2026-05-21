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

func TestNewDoneResp(t *testing.T) {
	resp := NewDoneResp()
	if resp == nil {
		t.Fatal("expected non-nil doneResponse")
	}
}

func TestDoneResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name        string
		readNFunc   func(n int) ([]byte, error)
		expectErr   bool
		warningCode uint16
		rows        uint32
		rowID       uint32
		serialID    int32
	}{
		{
			name: "read response error",
			readNFunc: func(n int) ([]byte, error) {
				return nil, errors.New("read failed")
			},
			expectErr: true,
		},
		{
			name: "decode success",
			readNFunc: func(n int) ([]byte, error) {
				if n != 14 {
					t.Fatalf("expected read size 14, got %d", n)
				}

				buf := make([]byte, 14)

				binary.BigEndian.PutUint16(buf[0:2], 10)
				binary.BigEndian.PutUint32(buf[2:6], 100)
				binary.BigEndian.PutUint32(buf[6:10], 200)
				binary.BigEndian.PutUint32(buf[10:14], uint32(300))

				return buf, nil
			},
			warningCode: 10,
			rows:        100,
			rowID:       200,
			serialID:    300,
		},
		{
			name: "decode negative serial id",
			readNFunc: func(n int) ([]byte, error) {
				buf := make([]byte, 14)

				binary.BigEndian.PutUint16(buf[0:2], 1)
				binary.BigEndian.PutUint32(buf[2:6], 2)
				binary.BigEndian.PutUint32(buf[6:10], 3)
				binary.BigEndian.PutUint32(buf[10:14], 0xFFFFFFFF)

				return buf, nil
			},
			warningCode: 1,
			rows:        2,
			rowID:       3,
			serialID:    -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &doneResponse{}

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

			if result.SqType != constants.SQ_DONE {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_DONE, result.SqType)
			}

			if result.WarningCode != tt.warningCode {
				t.Fatalf("expected WarningCode %d, got %d", tt.warningCode, result.WarningCode)
			}

			if result.Rows != tt.rows {
				t.Fatalf("expected Rows %d, got %d", tt.rows, result.Rows)
			}

			if result.RowID != tt.rowID {
				t.Fatalf("expected RowID %d, got %d", tt.rowID, result.RowID)
			}

			if result.SerialID != tt.serialID {
				t.Fatalf("expected SerialID %d, got %d", tt.serialID, result.SerialID)
			}
		})
	}
}
