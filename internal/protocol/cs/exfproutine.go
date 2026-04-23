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

type exfproutineMessage struct {
	sqType     constants.ProtocolType
	handler    uint32
	numBind    uint16
	sendFparam bool
}

func NewExfproutineMsg(handler uint32, numBind uint16, sendFparam bool) *exfproutineMessage {
	return &exfproutineMessage{
		sqType:     constants.SQ_EXFPROUTINE,
		handler:    handler,
		numBind:    numBind,
		sendFparam: sendFparam,
	}
}

func (e *exfproutineMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(e.sqType)); err != nil {
		return nil, util.Wrap("encode_exfroutine_type", util.KindIO, "failed to write message type", err)
	}
	if err := util.WriteUInt(&buf, e.handler); err != nil {
		return nil, util.Wrap("encode_exfroutine_handler", util.KindIO, "failed to write handler", err)
	}
	if err := util.WriteUShort(&buf, e.numBind); err != nil {
		return nil, util.Wrap("encode_exfroutine_numBind", util.KindIO, "failed to write numBind", err)
	}
	if err := util.WriteUShort(&buf, util.BoolToUInt16(e.sendFparam)); err != nil {
		return nil, util.Wrap("encode_exfroutine_sendFparam", util.KindIO, "failed to write sendFparam", err)
	}
	return buf.Bytes(), nil
}

func (e *exfproutineMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return e.sqType.String(), []protocol.PacketAttribute{
		{Key: "Handler", Value: e.handler},
		{Key: "NumBind", Value: e.numBind},
		{Key: "SendFparam", Value: e.sendFparam},
	}
}
