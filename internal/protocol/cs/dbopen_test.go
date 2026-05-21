// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewDBOpenMsg(t *testing.T) {

	msg := NewDBOpenMsg("testdb")

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_DBOPEN {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.dbname != "testdb" {
		t.Fatalf("unexpected dbname: %s", msg.dbname)
	}

	if msg.exclusive != NOTEXCLUSIVE {
		t.Fatalf("unexpected exclusive: %d", msg.exclusive)
	}
}

func TestDBOpenMessageEncodeMsg(t *testing.T) {

	msg := &dbOpenMessage{
		sqType:    constants.SQ_DBOPEN,
		dbname:    "demo",
		exclusive: EXCLUSIVE,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) < 10 {
		t.Fatalf("unexpected encoded length: %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_DBOPEN) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	nameLen := binary.BigEndian.Uint16(data[2:4])

	if nameLen != 4 {
		t.Fatalf("unexpected dbname len: %d", nameLen)
	}

	name := string(data[4:8])

	if name != "demo" {
		t.Fatalf("unexpected dbname: %s", name)
	}

	exclusive := binary.BigEndian.Uint16(data[len(data)-2:])

	if exclusive != uint16(EXCLUSIVE) {
		t.Fatalf("unexpected exclusive: %d", exclusive)
	}
}

func TestDBOpenMessagePacketAttributes(t *testing.T) {

	msg := &dbOpenMessage{
		sqType:    constants.SQ_DBOPEN,
		dbname:    "mydb",
		exclusive: EXCLUSIVE,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_DBOPEN.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 2 {
		t.Fatalf("expected 2 attrs, got %d", len(attrs))
	}

	if attrs[0].Key != "DBname" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}

	if attrs[0].Value != "mydb" {
		t.Fatalf("unexpected dbname value: %v", attrs[0].Value)
	}

	if attrs[1].Key != "Exclusive" {
		t.Fatalf("unexpected key: %s", attrs[1].Key)
	}

	if attrs[1].Value != EXCLUSIVE {
		t.Fatalf("unexpected exclusive value: %v", attrs[1].Value)
	}
}
