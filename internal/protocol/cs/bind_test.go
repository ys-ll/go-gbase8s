// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
)

func TestNewBindMsg(t *testing.T) {

	idesc := &protocol.IdescResponse{
		Fields: []protocol.IdescField{
			{
				SqlType: constants.SQLINT,
			},
		},
	}

	args := []any{123}

	msg := NewBindMsg(args, idesc, nil, nil)

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_BIND {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.shCnt != 1 {
		t.Fatalf("unexpected shCnt: %d", msg.shCnt)
	}

	if len(msg.args) != 1 {
		t.Fatalf("unexpected args len: %d", len(msg.args))
	}

	if msg.idesc != idesc {
		t.Fatal("idesc not equal")
	}
}

func TestBindMessageEncodeMsg(t *testing.T) {

	idesc := &protocol.IdescResponse{
		Fields: []protocol.IdescField{
			{
				SqlType: constants.SQLINT,
			},
		},
	}

	msg := &bindMessage{
		sqType: constants.SQ_BIND,
		shCnt:  1,
		args:   []any{int32(100)},
		idesc:  idesc,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) < 4 {
		t.Fatalf("unexpected encoded length: %d", len(data))
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_BIND) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	shCnt := binary.BigEndian.Uint16(data[2:4])

	if shCnt != 1 {
		t.Fatalf("unexpected shCnt: %d", shCnt)
	}
}

func TestBindMessageEncodeMsgNoArgs(t *testing.T) {

	msg := &bindMessage{
		sqType: constants.SQ_BIND,
		shCnt:  0,
		args:   nil,
		idesc:  nil,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected no arg error: %v", err)
	}

	if data != nil {
		t.Fatalf("expected nil data, got %v", data)
	}
}

func TestBindMessagePrintvalues(t *testing.T) {

	buf := &bytes.Buffer{}

	msg := &bindMessage{
		shCnt: 1,
		args:  []any{1},
		idesc: &protocol.IdescResponse{
			Fields: []protocol.IdescField{
				{
					SqlType: constants.SQLINT,
				},
			},
		},
	}

	err := msg.printValues(buf)
	if err != nil {
		t.Fatalf("unexpected printvalues error: %v", err)
	}

	if buf.Len() == 0 {
		t.Fatal("expected encoded data")
	}
}

func TestBindMessagePrintvaluesMismatch(t *testing.T) {

	buf := &bytes.Buffer{}

	msg := &bindMessage{
		shCnt: 1,
		args:  []any{1},
		idesc: &protocol.IdescResponse{
			Fields: []protocol.IdescField{},
		},
	}

	err := msg.printValues(buf)
	if err == nil {
		t.Fatal("expected mismatch error")
	}

	if !strings.Contains(err.Error(), "parameter count mismatch") {
		t.Fatalf("unexpected printvalues mismatch error: %v", err)
	}
}

func TestBindMessagePacketAttributes(t *testing.T) {

	msg := &bindMessage{
		sqType: constants.SQ_BIND,
		shCnt:  1,
		args:   []any{123},
		idesc: &protocol.IdescResponse{
			Fields: []protocol.IdescField{
				{
					SqlType: constants.SQLINT,
				},
			},
		},
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_BIND.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %d", len(attrs))
	}

	if attrs[0].Key != "Fields" {
		t.Fatalf("unexpected key: %s", attrs[0].Key)
	}
}

func TestBindMessagePacketAttributesNoSend(t *testing.T) {

	msg := &bindMessage{
		sqType: constants.SQ_BIND,
		shCnt:  0,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_BIND.String() {
		t.Fatalf("unexpected send name: %s", name)
	}

	if len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %d", len(attrs))
	}

	if attrs[0].Key != "IsSend" {
		t.Fatalf("unexpected send key: %s", attrs[0].Key)
	}

	if attrs[0].Value != "NO" {
		t.Fatalf("unexpected send value: %v", attrs[0].Value)
	}
}
