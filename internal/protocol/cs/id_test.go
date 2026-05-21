// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewIdMsg(t *testing.T) {

	msg := NewIdMsg(100)

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_ID {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.stmtId != 100 {
		t.Fatalf("unexpected stmtId: %d", msg.stmtId)
	}
}

func TestIdMessageEncodeMsg(t *testing.T) {

	msg := &idMessage{
		sqType: constants.SQ_ID,
		stmtId: 200,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) != 4 {
		t.Fatalf("expected 4 bytes, got %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_ID) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	stmtId := binary.BigEndian.Uint16(data[2:4])

	if stmtId != 200 {
		t.Fatalf("unexpected stmtId: %d", stmtId)
	}
}

func TestIdMessagePacketAttributes(t *testing.T) {

	msg := &idMessage{
		sqType: constants.SQ_ID,
		stmtId: 321,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_ID.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %d", len(attrs))
	}

	if attrs[0].Key != "StmtId" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}

	if attrs[0].Value != uint16(321) {
		t.Fatalf("unexpected value: %v", attrs[0].Value)
	}
}
