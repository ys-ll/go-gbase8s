// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewFetchBlobMsg(t *testing.T) {

	header := []byte{1, 2, 3, 4}

	msg := NewFetchBlobMsg(header)

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_FETCHBLOB {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if len(msg.headerBuffer) != 4 {
		t.Fatalf("unexpected header buffer len: %d", len(msg.headerBuffer))
	}
}

func TestFetchBlobMessageEncodeMsg(t *testing.T) {

	header := []byte{10, 20, 30, 40}

	msg := &fetchBlobMessage{
		sqType:       constants.SQ_FETCHBLOB,
		headerBuffer: header,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) != 6 {
		t.Fatalf("expected 6 bytes, got %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_FETCHBLOB) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	if data[2] != 10 ||
		data[3] != 20 ||
		data[4] != 30 ||
		data[5] != 40 {
		t.Fatalf("unexpected header buffer data")
	}
}

func TestFetchBlobMessagePacketAttributes(t *testing.T) {

	msg := &fetchBlobMessage{
		sqType:       constants.SQ_FETCHBLOB,
		headerBuffer: []byte{1, 2},
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_FETCHBLOB.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 0 {
		t.Fatalf("expected empty attrs")
	}
}
