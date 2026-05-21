// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewNfetchMsg(t *testing.T) {

	tests := []struct {
		name           string
		input          uint32
		expectBufSize  uint32
		expectFetchArr uint32
	}{
		{
			name:           "normal size",
			input:          8192,
			expectBufSize:  8192,
			expectFetchArr: 0,
		},
		{
			name:           "too small size",
			input:          100,
			expectBufSize:  1024 * 4,
			expectFetchArr: 0,
		},
		{
			name:           "too large size",
			input:          1024 * 102401,
			expectBufSize:  1024 * 102400,
			expectFetchArr: 0,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			msg := NewNfetchMsg(tt.input)

			if msg == nil {
				t.Fatal("expected non nil")
			}

			if msg.sqType != constants.SQ_NFETCH {
				t.Fatalf("unexpected sqType: %v", msg.sqType)
			}

			if msg.BufferSize != tt.expectBufSize {
				t.Fatalf("expected BufferSize %d, got %d",
					tt.expectBufSize,
					msg.BufferSize)
			}

			if msg.FetchArrSize != tt.expectFetchArr {
				t.Fatalf("expected FetchArrSize %d, got %d",
					tt.expectFetchArr,
					msg.FetchArrSize)
			}
		})
	}
}

func TestNfetchMessageEncodeMsg(t *testing.T) {

	msg := &nfetchMessage{
		sqType:       constants.SQ_NFETCH,
		BufferSize:   4096,
		FetchArrSize: 0,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) != 8 {
		t.Fatalf("expected 8 bytes, got %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_NFETCH) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	bufferSize := binary.BigEndian.Uint32(data[2:6])

	if bufferSize != 4096 {
		t.Fatalf("unexpected buffer size: %d", bufferSize)
	}

	padding := binary.BigEndian.Uint16(data[6:8])

	if padding != 0 {
		t.Fatalf("expected padding 0, got %d", padding)
	}
}

func TestNfetchMessagePacketAttributes(t *testing.T) {

	msg := &nfetchMessage{
		sqType:       constants.SQ_NFETCH,
		BufferSize:   8192,
		FetchArrSize: 16,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_NFETCH.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 2 {
		t.Fatalf("expected 2 attrs, got %d", len(attrs))
	}

	if attrs[0].Key != "TupleBufferSize" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}

	if attrs[0].Value != uint32(8192) {
		t.Fatalf("unexpected value: %v", attrs[0].Value)
	}

	if attrs[1].Key != "FetchArraySize" {
		t.Fatalf("unexpected key: %s", attrs[1].Key)
	}

	if attrs[1].Value != uint32(16) {
		t.Fatalf("unexpected value: %v", attrs[1].Value)
	}
}
