// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const cursorName = "go_cursor_name_1"

type curnameMessage struct {
	sqType     constants.SQLCommandType
	cursorName string
}

func NewCurnameMsg() *curnameMessage {
	return &curnameMessage{
		sqType:     constants.SQ_CURNAME,
		cursorName: cursorName,
	}
}

func (c *curnameMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	op := util.Op("encode_curname")
	if err := transport.WriteUShort(&buf, uint16(c.sqType)); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write message type", err)
	}
	if err := transport.WritePadLenBlkStr(&buf, cursorName); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write cursor name", err)
	}
	return buf.Bytes(), nil
}

func (c *curnameMessage) PacketAttributes() (string, []transport.PacketAttribute) {
	return c.sqType.String(), []transport.PacketAttribute{
		{Key: "CursorName", Value: c.cursorName},
	}
}
