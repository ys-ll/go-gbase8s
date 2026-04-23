// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/parser"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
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
	if err := util.WriteUShort(&buf, uint16(b.sqType)); err != nil {
		return nil, util.Wrap("encode_bind", util.KindIO, "failed to write message type", err)
	}
	if err := util.WriteUShort(&buf, uint16(b.shCnt)); err != nil {
		return nil, util.Wrap("encode_bind", util.KindIO, "failed to write parameter count", err)
	}
	if b.shCnt > 0 {
		if err := b.printvalues(&buf); err != nil {
			return nil, util.Wrap("encode_bind", util.KindInternal, "failed to encode parameter values", err)
		}
	}
	return buf.Bytes(), nil
}

// printvalues
func (b *bindMessage) printvalues(buf *bytes.Buffer) error {
	if len(b.args) != len(b.idesc.Fields) {
		return util.Newf("bind_print_values", util.KindInvalidArg, "parameter count mismatch: got %d args, %d fields", len(b.args), len(b.idesc.Fields))
	}

	for i := 0; i < int(b.shCnt); i++ {
		err := parser.InputField(buf, b.args[i], b.idesc.Fields[i], b.callbackFunc)
		if err != nil {
			return util.Wrap("bind_print_values", util.KindInternal, fmt.Sprintf("failed to encode parameter %d", i), err)
		}
	}
	return nil
}

func (b *bindMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	if b.shCnt != 0 {
		var fieldAttrs []protocol.PacketAttribute
		for i, field := range b.idesc.Fields {
			tmpData := []protocol.PacketAttribute{
				{Key: "Type", Value: constants.TypeNameNullStr(field.SqlType)},
				{Key: "Data", Value: util.TruncateAny(b.args[i], 8)},
			}
			if field.ExtInfo.ExtID != 0 {
				tmpData = append(tmpData, []protocol.PacketAttribute{
					{Key: "ExtType", Value: field.ExtInfo.ExtTypeName},
				}...)
			}
			fieldAttrs = append(fieldAttrs, protocol.PacketAttribute{
				Key:   fmt.Sprintf("%d) Field", i),
				Value: tmpData,
			})
		}
		return b.sqType.String(), []protocol.PacketAttribute{
			{Key: "Fields", Value: fieldAttrs},
		}
	}
	return b.sqType.String(), []protocol.PacketAttribute{
		{Key: "IsSend", Value: "NO"},
	}
}
