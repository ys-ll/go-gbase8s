// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"
	"fmt"

	"gitee.com/GBase8s/go-gbase8s/internal/constants"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol"
	"gitee.com/GBase8s/go-gbase8s/internal/transport"
	"gitee.com/GBase8s/go-gbase8s/internal/typeconv"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const (
	direction = 1
)

type retTypeMessage struct {
	sqType    constants.ProtocolType
	data      []protocol.DescFieldInfo
	direction uint16
}

func NewRetTypeMsg(data []protocol.DescFieldInfo) *retTypeMessage {
	return &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		direction: direction,
		data:      data,
	}
}

func (r *retTypeMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	op := util.Op("encode_ret_type")
	if err := transport.WriteUShort(&buf, uint16(r.sqType)); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write message type", err)
	}
	if err := transport.WriteUShort(&buf, uint16(r.direction)); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write direction", err)
	}
	if err := transport.WriteUShort(&buf, uint16(len(r.data))); err != nil {
		return nil, op.Wrap(util.KindIO, "failed to write data length", err)
	}

	for i, v := range r.data {
		sqtype := uint16(typeconv.UdtConv(int(v.Type), v.ExtInfo.ExtID))
		if sqtype == constants.SQLBLOB || sqtype == constants.SQLCLOB {
			sqtype = constants.SQLSENDRECV
			r.data[i].Type = sqtype
		}
		if err := transport.WriteUShort(&buf, sqtype); err != nil {
			return nil, op.Wrap(util.KindIO, "failed to write field type", err)
		}

		if !typeconv.IsSimpleType(int(v.Type)) {
			if err := transport.WritePadLenBlkStr(&buf, v.ExtInfo.OwnerName); err != nil {
				return nil, op.Wrap(util.KindIO, "failed to write owner name", err)
			}
			if err := transport.WritePadLenBlkStr(&buf, v.ExtInfo.ExtTypeName); err != nil {
				return nil, op.Wrap(util.KindIO, "failed to write ext type name", err)
			}
		}

		if err := transport.WriteUInt(&buf, v.Len); err != nil {
			return nil, op.Wrap(util.KindIO, "failed to write field length", err)
		}
	}

	return buf.Bytes(), nil
}

func (r *retTypeMessage) PacketAttributes() (string, []transport.PacketAttribute) {
	var fieldAttrs []transport.PacketAttribute
	for i, field := range r.data {
		tmpData := []transport.PacketAttribute{
			{Key: "Type", Value: typeconv.TypeNameNullStr(field.Type)},
			{Key: "Len", Value: field.Len},
		}
		if field.ExtInfo.ExtID != 0 {
			tmpData = append(tmpData, []transport.PacketAttribute{
				{Key: "ExtTypeName", Value: field.ExtInfo.ExtTypeName},
			}...)
		}
		fieldAttrs = append(fieldAttrs, transport.PacketAttribute{
			Key:   fmt.Sprintf("%d) Field '%s'", i, field.Name),
			Value: tmpData,
		})
	}
	return r.sqType.String(), []transport.PacketAttribute{
		{Key: "Direction", Value: r.direction},
		{Key: "Fields", Value: fieldAttrs},
	}
}
