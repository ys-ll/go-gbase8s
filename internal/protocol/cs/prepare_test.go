// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"encoding/binary"
	"strings"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewPrepareMsg(t *testing.T) {

	msg := NewPrepareMsg(2, "select * from test")

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_PREPARE {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.bindNum != 2 {
		t.Fatalf("unexpected bindNum: %d", msg.bindNum)
	}

	if msg.sql != "select * from test" {
		t.Fatalf("unexpected sql: %s", msg.sql)
	}
}

func TestPrepareMessageEncodeMsg(t *testing.T) {

	msg := &prepareMessage{
		sqType:  constants.SQ_PREPARE,
		bindNum: 3,
		sql:     "select 1",
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) < 8 {
		t.Fatalf("unexpected data len: %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_PREPARE) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	bindNum := binary.BigEndian.Uint16(data[2:4])

	if bindNum != 3 {
		t.Fatalf("unexpected bindNum: %d", bindNum)
	}

	sqlLen := binary.BigEndian.Uint32(data[4:8])

	if sqlLen == 0 {
		t.Fatal("expected sql len > 0")
	}
}

func TestPrepareMessagePacketAttributes(t *testing.T) {

	msg := &prepareMessage{
		sqType:  constants.SQ_PREPARE,
		bindNum: 5,
		sql:     "select   *   from   test",
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_PREPARE.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 2 {
		t.Fatalf("expected 2 attrs, got %d", len(attrs))
	}

	if attrs[0].Key != "BindNum" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}

	if attrs[0].Value != uint16(5) {
		t.Fatalf("unexpected value: %v", attrs[0].Value)
	}

	if attrs[1].Key != "SQL" {
		t.Fatalf("unexpected key: %s", attrs[1].Key)
	}

	sql, ok := attrs[1].Value.(string)
	if !ok {
		t.Fatal("expected sql string")
	}

	if strings.Contains(sql, "   ") {
		t.Fatalf("expected compressed whitespace: %q", sql)
	}
}
