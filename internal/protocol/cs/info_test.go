// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.
package cs

import (
	"encoding/binary"
	"testing"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
)

func TestNewInfoMsg(t *testing.T) {

	msg := NewInfoMsg()

	if msg == nil {
		t.Fatal("expected non nil")
	}

	if msg.sqType != constants.SQ_INFO {
		t.Fatalf("unexpected sqType: %v", msg.sqType)
	}
}

func TestInfoMessageEncodeMsg(t *testing.T) {

	msg := &infoMessage{
		sqType: constants.SQ_INFO,
		envPairs: map[string]string{
			"KEY1": "VALUE1",
			"KEY2": "VALUE2",
		},
	}

	data, err := msg.EncodeMsg()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sqType := binary.BigEndian.Uint16(data[0:2])

	if sqType != uint16(constants.SQ_INFO) {
		t.Fatalf("unexpected sqType: %d", sqType)
	}

	infoEnv := binary.BigEndian.Uint16(data[2:4])

	if infoEnv != 6 {
		t.Fatalf("unexpected info env: %d", infoEnv)
	}

	final1 := binary.BigEndian.Uint16(data[len(data)-4 : len(data)-2])

	if final1 != 0 {
		t.Fatalf("unexpected end marker: %d", final1)
	}

	final2 := binary.BigEndian.Uint16(data[len(data)-2:])

	if final2 != 0 {
		t.Fatalf("unexpected final marker: %d", final2)
	}
}

func TestInfoMessagePacketAttributes(t *testing.T) {

	msg := &infoMessage{
		sqType: constants.SQ_INFO,
	}

	name, attrs := msg.PacketAttributes()

	if name != constants.SQ_INFO.String() {
		t.Fatalf("unexpected name: %s", name)
	}

	if len(attrs) != 0 {
		t.Fatalf("expected empty attrs")
	}
}
