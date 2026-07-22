// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"
	"fmt"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/parser"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type bindMessage struct {
	sqType       constants.ProtocolType
	idesc        *protocol.IdescResponse
	shCnt        uint16
	args         []any
	callbackFunc parser.LoWorkFunc
}

func NewBindMsg(args []any, idesc *protocol.IdescResponse, callbackFunc parser.LoWorkFunc) *bindMessage {
	return &bindMessage{
		sqType:       constants.SQ_BIND,
		shCnt:        uint16(len(args)),
		args:         args,
		idesc:        idesc,
		callbackFunc: callbackFunc,
	}
}

func (b *bindMessage) EncodeMsg() ([]byte, error) {
	if b.shCnt == 0 {
		return nil, nil
	}
	var buf bytes.Buffer
	op := util.Op("encode_bind")
	if err := transport.WriteUShort(&buf, uint16(b.sqType)); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write message type", err)
	}
	if err := transport.WriteUShort(&buf, uint16(b.shCnt)); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write parameter count", err)
	}
	if b.shCnt > 0 {
		if err := b.printValues(&buf); err != nil {
			return nil, op.Wrap(util.KindInternal, "failed to encode parameter values", err)
		}
	}
	return buf.Bytes(), nil
}

func (b *bindMessage) printValues(buf *bytes.Buffer) error {
	op := util.Op("bind_print_values")
	if len(b.args) != len(b.idesc.Fields) {
		return op.Newf(util.KindInvalidArg, "parameter count mismatch: got %d args, %d fields", len(b.args), len(b.idesc.Fields))
	}

	for i := 0; i < int(b.shCnt); i++ {
		err := parser.InputField(buf, b.args[i], b.idesc.Fields[i], b.callbackFunc)
		if err != nil {
			return op.Wrap(util.KindInternal, fmt.Sprintf("failed to encode parameter %d", i), err)
		}
	}
	return nil
}

func (b *bindMessage) PacketAttributes() (string, []transport.PacketAttribute) {
	if b.shCnt != 0 {
		var fieldAttrs []transport.PacketAttribute
		for i, field := range b.idesc.Fields {
			tmpData := []transport.PacketAttribute{
				{Key: "Type", Value: typeconv.TypeNameNullStr(field.SqlType)},
				{Key: "Data", Value: util.TruncateAny(b.args[i], 8)},
			}
			if field.ExtInfo.ExtID != 0 {
				tmpData = append(tmpData, []transport.PacketAttribute{
					{Key: "ExtType", Value: field.ExtInfo.ExtTypeName},
				}...)
			}
			fieldAttrs = append(fieldAttrs, transport.PacketAttribute{
				Key:   fmt.Sprintf("%d) Field", i),
				Value: tmpData,
			})
		}
		return b.sqType.String(), []transport.PacketAttribute{
			{Key: "Fields", Value: fieldAttrs},
		}
	}
	return b.sqType.String(), []transport.PacketAttribute{
		{Key: "IsSend", Value: "NO"},
	}
}
