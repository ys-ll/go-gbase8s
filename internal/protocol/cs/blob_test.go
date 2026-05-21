// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewBlobMsg(t *testing.T) {

	msg := NewBlobMsg("hello")

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_BLOB {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.data != "hello" {
		t.Fatalf("unexpected data: %s", msg.data)
	}
}

func TestBlobMessageEncodeMsg(t *testing.T) {

	dataStr := strings.Repeat("a", BLOB_BUF_SIZE+10)

	msg := &blobMessage{
		sqType: constants.SQ_BLOB,
		data:   dataStr,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	offset := 0

	firstType := binary.BigEndian.Uint16(data[offset : offset+2])

	if firstType != uint16(constants.SQ_BLOB) {
		t.Fatalf("unexpected first sqType: %d", firstType)
	}

	offset += 2

	firstLen := binary.BigEndian.Uint16(data[offset : offset+2])

	if int(firstLen) != BLOB_BUF_SIZE {
		t.Fatalf("unexpected first chunk len: %d", firstLen)
	}

	offset += 2 + int(firstLen)

	if firstLen%2 != 0 {
		offset++
	}

	secondType := binary.BigEndian.Uint16(data[offset : offset+2])

	if secondType != uint16(constants.SQ_BLOB) {
		t.Fatalf("unexpected second sqType: %d", secondType)
	}

	offset += 2

	secondLen := binary.BigEndian.Uint16(data[offset : offset+2])

	if int(secondLen) != 10 {
		t.Fatalf("unexpected second chunk len: %d", secondLen)
	}

	offset += 2 + int(secondLen)

	if secondLen%2 != 0 {
		offset++
	}

	endType := binary.BigEndian.Uint16(data[offset : offset+2])

	if endType != uint16(constants.SQ_BLOB) {
		t.Fatalf("unexpected end sqType: %d", endType)
	}

	offset += 2

	endLen := binary.BigEndian.Uint16(data[offset : offset+2])

	if endLen != 0 {
		t.Fatalf("unexpected end marker len: %d", endLen)
	}
}

func TestBlobMessagePacketAttributes(t *testing.T) {

	dataStr := strings.Repeat("x", 3000)

	msg := &blobMessage{
		sqType: constants.SQ_BLOB,
		data:   dataStr,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_BLOB.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %d", len(attrs))
	}

	if attrs[0].Key != "DataStat" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}

	expected := fmt.Sprintf(
		"<%d bytes of BLOB DATA> %d batch",
		len(dataStr),
		len(dataStr)/BLOB_BUF_SIZE+1,
	)

	if attrs[0].Value != expected {
		t.Fatalf("unexpected value: %v", attrs[0].Value)
	}
}
