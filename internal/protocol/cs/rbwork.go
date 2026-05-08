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

type rbworkMessage struct {
	sqType    constants.ProtocolType
	savePoint uint16
}

func NewRbworkMsg() *rbworkMessage {
	return &rbworkMessage{
		sqType:    constants.SQ_RBWORK,
		savePoint: 0,
	}
}

func (r *rbworkMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(r.sqType)); err != nil {
		return nil, util.Wrap("encode_rbwork", util.KindIO, "failed to write message type", err)
	}
	if err := util.WriteUShort(&buf, uint16(r.savePoint)); err != nil {
		return nil, util.Wrap("encode_rbwork", util.KindIO, "failed to write save point", err)
	}
	return buf.Bytes(), nil
}

func (r *rbworkMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return r.sqType.String(), []protocol.PacketAttribute{
		{Key: "SavePoint", Value: r.savePoint},
	}
}
