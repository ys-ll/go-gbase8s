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

func TestNewXactstatResp(t *testing.T) {
	resp := NewXactstatResp()
	if resp == nil {
		t.Fatal("expected non-nil xactstatResponse")
	}
}

func TestXactstatResponseDecodeMsg(t *testing.T) {
	tests := []struct {
		name      string
		readNFunc func(n int) ([]byte, error)
		expectErr bool
		event     uint16
		newLevel  uint16
		oldLevel  uint16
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
				if n != 6 {
					t.Fatalf("expected read size 6, got %d", n)
				}

				buf := make([]byte, 6)

				binary.BigEndian.PutUint16(buf[0:2], 10)
				binary.BigEndian.PutUint16(buf[2:4], 20)
				binary.BigEndian.PutUint16(buf[4:6], 30)

				return buf, nil
			},
			event:    10,
			newLevel: 20,
			oldLevel: 30,
		},
		{
			name: "decode zero values",
			readNFunc: func(n int) ([]byte, error) {
				return make([]byte, 6), nil
			},
			event:    0,
			newLevel: 0,
			oldLevel: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := &mockTransport{
				readNFunc: tt.readNFunc,
			}

			resp := &xactstatResponse{}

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

			if result.SqType != constants.SQ_XACTSTAT {
				t.Fatalf("expected SqType %d, got %d", constants.SQ_XACTSTAT, result.SqType)
			}

			if result.Event != tt.event {
				t.Fatalf("expected Event %d, got %d", tt.event, result.Event)
			}

			if result.NewLevel != tt.newLevel {
				t.Fatalf("expected NewLevel %d, got %d", tt.newLevel, result.NewLevel)
			}

			if result.OldLevel != tt.oldLevel {
				t.Fatalf("expected OldLevel %d, got %d", tt.oldLevel, result.OldLevel)
			}
		})
	}
}
