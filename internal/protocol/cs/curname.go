// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

const cursorName = "go_cursor_name_1"

type curnameMessage struct {
	sqType     constants.ProtocolType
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
	if err := util.WriteUShort(&buf, uint16(c.sqType)); err != nil {
		return nil, util.Wrap("encode_curname", util.KindIO, "failed to write message type", err)
	}
	if err := util.WritePadLenBlkStr(&buf, cursorName); err != nil {
		return nil, util.Wrap("encode_curname", util.KindIO, "failed to write cursor name", err)
	}
	return buf.Bytes(), nil
}

func (c *curnameMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return c.sqType.String(), []protocol.PacketAttribute{
		{Key: "CursorName", Value: c.cursorName},
	}
}
