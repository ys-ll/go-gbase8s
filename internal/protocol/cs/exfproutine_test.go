// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewExfproutineMsg(t *testing.T) {

	msg := NewExfproutineMsg(100, 2, true)

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_EXFPROUTINE {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.handler != 100 {
		t.Fatalf("unexpected handler: %d", msg.handler)
	}

	if msg.numBind != 2 {
		t.Fatalf("unexpected numBind: %d", msg.numBind)
	}

	if !msg.sendFparam {
		t.Fatal("expected sendFparam true")
	}
}

func TestExfproutineMessageEncodeMsg(t *testing.T) {

	msg := &exfproutineMessage{
		sqType:     constants.SQ_EXFPROUTINE,
		handler:    12345,
		numBind:    8,
		sendFparam: true,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) != 10 {
		t.Fatalf("expected 10 bytes, got %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_EXFPROUTINE) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	handler := binary.BigEndian.Uint32(data[2:6])

	if handler != 12345 {
		t.Fatalf("unexpected handler: %d", handler)
	}

	numBind := binary.BigEndian.Uint16(data[6:8])

	if numBind != 8 {
		t.Fatalf("unexpected numBind: %d", numBind)
	}

	sendFparam := binary.BigEndian.Uint16(data[8:10])

	if sendFparam != 1 {
		t.Fatalf("unexpected sendFparam: %d", sendFparam)
	}
}

func TestExfproutineMessagePacketAttributes(t *testing.T) {

	msg := &exfproutineMessage{
		sqType:     constants.SQ_EXFPROUTINE,
		handler:    999,
		numBind:    3,
		sendFparam: false,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_EXFPROUTINE.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 3 {
		t.Fatalf("expected 3 attrs, got %d", len(attrs))
	}

	if attrs[0].Key != "Handler" {
		t.Fatalf("unexpected key0: %s", attrs[0].Key)
	}

	if attrs[0].Value != uint32(999) {
		t.Fatalf("unexpected handler value: %v", attrs[0].Value)
	}

	if attrs[1].Key != "NumBind" {
		t.Fatalf("unexpected key1: %s", attrs[1].Key)
	}

	if attrs[1].Value != uint16(3) {
		t.Fatalf("unexpected numBind value: %v", attrs[1].Value)
	}

	if attrs[2].Key != "SendFparam" {
		t.Fatalf("unexpected key2: %s", attrs[2].Key)
	}

	if attrs[2].Value != false {
		t.Fatalf("unexpected sendFparam value: %v", attrs[2].Value)
	}
}
