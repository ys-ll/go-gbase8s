// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewCommandMsg(t *testing.T) {

	msg := NewCommandMsg("select * from systables")

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_COMMAND {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.bindNum != 0 {
		t.Fatalf("unexpected bindNum: %d", msg.bindNum)
	}

	if msg.sql != "select * from systables" {
		t.Fatalf("unexpected sql: %s", msg.sql)
	}
}

func TestCommandMessageEncodeMsg(t *testing.T) {

	var sql1 = "select 1"
	msg := &commandMessage{
		sqType:  constants.SQ_COMMAND,
		bindNum: 2,
		sql:     sql1,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) < 8 {
		t.Fatalf("unexpected encoded length: %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_COMMAND) {
		t.Fatalf("unexpected sqType1: %d", sqType)
	}

	bindNum := binary.BigEndian.Uint16(data[2:4])

	if bindNum != 2 {
		t.Fatalf("unexpected bindNum1: %d", bindNum)
	}

	sqlLen := binary.BigEndian.Uint32(data[4:8])

	if int(sqlLen) != len(sql1) {
		t.Fatalf("unexpected sql len1: %d", sqlLen)
	}

	sql := string(data[8 : 8+sqlLen])

	if sql != sql1 {
		t.Fatalf("unexpected sql1: %s", sql)
	}
}

func TestCommandMessagePacketAttributes(t *testing.T) {

	msg := &commandMessage{
		sqType:  constants.SQ_COMMAND,
		bindNum: 5,
		sql:     "select    *    from   test",
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_COMMAND.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 2 {
		t.Fatalf("expected 2 attrs, got %d", len(attrs))
	}

	if attrs[0].Key != "BindNum" {
		t.Fatalf("unexpected key0: %s", attrs[0].Key)
	}

	if attrs[0].Value != uint16(5) {
		t.Fatalf("unexpected bindNum value0: %v", attrs[0].Value)
	}

	if attrs[1].Key != "SQL" {
		t.Fatalf("unexpected key2: %s", attrs[1].Key)
	}

	if attrs[1].Value != "select * from test" {
		t.Fatalf("unexpected sql value1: %v", attrs[1].Value)
	}
}
