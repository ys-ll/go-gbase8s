// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewCurnameMsg(t *testing.T) {

	msg := NewCurnameMsg()

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_CURNAME {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.cursorName != cursorName {
		t.Fatalf("unexpected cursorName: %s", msg.cursorName)
	}
}

func TestCurnameMessageEncodeMsg(t *testing.T) {

	msg := &curnameMessage{
		sqType:     constants.SQ_CURNAME,
		cursorName: cursorName,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) < 4 {
		t.Fatalf("unexpected encoded length: %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_CURNAME) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	nameLen := binary.BigEndian.Uint16(data[2:4])

	if int(nameLen) != len(cursorName) {
		t.Fatalf("unexpected cursor name len: %d", nameLen)
	}

	name := string(data[4 : 4+nameLen])

	if name != cursorName {
		t.Fatalf("unexpected cursor name: %s", name)
	}
}

func TestCurnameMessagePacketAttributes(t *testing.T) {

	msg := &curnameMessage{
		sqType:     constants.SQ_CURNAME,
		cursorName: cursorName,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_CURNAME.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %d", len(attrs))
	}

	if attrs[0].Key != "CursorName" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}

	if attrs[0].Value != cursorName {
		t.Fatalf("unexpected value: %v", attrs[0].Value)
	}
}
