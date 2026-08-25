// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
)

func TestNewRetTypeMsg(t *testing.T) {
	fields := []protocol.DescFieldInfo{
		{
			Type: constants.SQLINT,
			Len:  4,
			Name: "id",
		},
	}

	msg := NewRetTypeMsg(fields)

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_RET_TYPE {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}

	if msg.direction != direction {
		t.Fatalf("unexpected direction: %d", msg.direction)
	}

	if len(msg.data) != 1 {
		t.Fatalf("unexpected data len: %d", len(msg.data))
	}
}

func TestRetTypeMessageEncodeMsgEmpty(t *testing.T) {
	msg := &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		direction: direction,
		data:      nil,
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("case:tem unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("case:tem expected encoded data")
	}
}

func TestRetTypeMessageEncodeMsgSimpleType(t *testing.T) {
	msg := &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		direction: direction,
		data: []protocol.DescFieldInfo{
			{
				Type: constants.SQLINT,
				Len:  4,
				Name: "id",
			},
		},
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("case:emst unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("case:emst expected encoded data")
	}
}

func TestRetTypeMessageEncodeMsgExtType(t *testing.T) {
	msg := &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		direction: direction,
		data: []protocol.DescFieldInfo{
			{
				Type: constants.SQLUDTFIXED,
				Len:  128,
				Name: "obj",
				ExtInfo: protocol.DescExtInfo{
					ExtID:       100,
					OwnerName:   "owner",
					ExtTypeName: "custom_type",
				},
			},
		},
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("case:emtt unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("case:emtt expected encoded data")
	}
}

func TestRetTypeMessagePacketAttributesEmpty(t *testing.T) {
	msg := &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		direction: direction,
		data:      nil,
	}

	name, attrs := msg.PacketAttributes()

	if name == "" {
		t.Fatal("expected name")
	}

	if len(attrs) != 2 {
		t.Fatalf("unexpected attrs len0: %d", len(attrs))
	}
}

func TestRetTypeMessagePacketAttributesSimple(t *testing.T) {
	msg := &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		direction: direction,
		data: []protocol.DescFieldInfo{
			{
				Type: constants.SQLVCHAR,
				Len:  255,
				Name: "username",
			},
		},
	}

	name, attrs := msg.PacketAttributes()

	if name == "" {
		t.Fatal("expected name1")
	}

	if len(attrs) != 2 {
		t.Fatalf("unexpected attrs len1: %d", len(attrs))
	}

	fields, ok := attrs[1].Value.([]transport.PacketAttribute)
	if !ok {
		t.Fatal("expected []PacketAttribute")
	}

	if len(fields) != 1 {
		t.Fatalf("unexpected fields len1: %d", len(fields))
	}
}

func TestRetTypeMessagePacketAttributesExtType(t *testing.T) {
	msg := &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		direction: direction,
		data: []protocol.DescFieldInfo{
			{
				Type: constants.SQLUDTFIXED,
				Len:  64,
				Name: "custom",
				ExtInfo: protocol.DescExtInfo{
					ExtID:       1,
					ExtTypeName: "my_type",
				},
			},
		},
	}

	_, attrs := msg.PacketAttributes()

	fields := attrs[1].Value.([]transport.PacketAttribute)

	if len(fields) != 1 {
		t.Fatalf("unexpected fields len")
	}

	field := fields[0]

	if field.Key != "0) Field 'custom'" {
		t.Fatalf("unexpected field key: %s", field.Key)
	}
}
