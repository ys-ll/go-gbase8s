// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type prepareMessage struct {
	sqType  constants.ProtocolType
	bindNum uint16
	sql     string
}

func NewPrepareMsg(bnum uint16, sql string) *prepareMessage {
	return &prepareMessage{
		sqType:  constants.SQ_PREPARE,
		bindNum: bnum,
		sql:     sql,
	}
}

func (p *prepareMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(p.sqType)); err != nil {
		return nil, util.Wrap("encode_prepare", util.KindIO, "failed to write message type", err)
	}
	if err := util.WriteUShort(&buf, p.bindNum); err != nil {
		return nil, util.Wrap("encode_prepare", util.KindIO, "failed to write bind number", err)
	}
	if err := util.WritePad4LenBlkStr(&buf, p.sql); err != nil {
		return nil, util.Wrap("encode_prepare", util.KindIO, "failed to write sql statement", err)
	}
	return buf.Bytes(), nil
}

func (p *prepareMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return p.sqType.String(), []protocol.PacketAttribute{
		{Key: "BindNum", Value: p.bindNum},
		{Key: "SQL", Value: util.CompressWhitespace(p.sql)},
	}
}
