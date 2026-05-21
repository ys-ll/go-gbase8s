// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewRbworkMsg(t *testing.T) {

	msg := NewRbworkMsg()

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_RBWORK {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.savePoint != 0 {
		t.Fatalf("unexpected savePoint: %d", msg.savePoint)
	}
}

func TestRbworkMessageEncodeMsg(t *testing.T) {

	msg := &rbworkMessage{
		sqType:    constants.SQ_RBWORK,
		savePoint: 10,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) != 4 {
		t.Fatalf("expected 4 bytes, got %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_RBWORK) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	savePoint := binary.BigEndian.Uint16(data[2:4])

	if savePoint != 10 {
		t.Fatalf("unexpected savePoint: %d", savePoint)
	}
}

func TestRbworkMessagePacketAttributes(t *testing.T) {

	msg := &rbworkMessage{
		sqType:    constants.SQ_RBWORK,
		savePoint: 99,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_RBWORK.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %d", len(attrs))
	}

	if attrs[0].Key != "SavePoint" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}

	if attrs[0].Value != uint16(99) {
		t.Fatalf("unexpected value: %v", attrs[0].Value)
	}
}
