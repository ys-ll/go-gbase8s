// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"bytes"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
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
	if err := util.WriteUShort(&buf, uint16(r.sqType)); err != nil {
		return nil, util.Wrap("encode_ret_type", util.KindIO, "failed to write message type", err)
	}
	if err := util.WriteUShort(&buf, uint16(r.direction)); err != nil {
		return nil, util.Wrap("encode_ret_type", util.KindIO, "failed to write direction", err)
	}
	if err := util.WriteUShort(&buf, uint16(len(r.data))); err != nil {
		return nil, util.Wrap("encode_ret_type", util.KindIO, "failed to write data length", err)
	}

	for i, v := range r.data {
		sqtype := uint16(constants.UdtConv(int(v.Type), v.ExtInfo.ExtID))
		if sqtype == constants.SQLBLOB || sqtype == constants.SQLCLOB {
			sqtype = constants.SQLSENDRECV
			r.data[i].Type = sqtype
		}
		if err := util.WriteUShort(&buf, sqtype); err != nil {
			return nil, util.Wrap("encode_ret_type", util.KindIO, "failed to write field type", err)
		}

		if !constants.IsSimpleType(int(v.Type)) {
			if err := util.WritePadLenBlkStr(&buf, v.ExtInfo.OwnerName); err != nil {
				return nil, util.Wrap("encode_ret_type", util.KindIO, "failed to write owner name", err)
			}
			if err := util.WritePadLenBlkStr(&buf, v.ExtInfo.ExtTypeName); err != nil {
				return nil, util.Wrap("encode_ret_type", util.KindIO, "failed to write ext type name", err)
			}
		}

		if err := util.WriteUInt(&buf, v.Len); err != nil {
			return nil, util.Wrap("encode_ret_type", util.KindIO, "failed to write field length", err)
		}
	}

	return buf.Bytes(), nil
}

func (r *retTypeMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	var fieldAttrs []protocol.PacketAttribute
	for i, field := range r.data {
		tmpData := []protocol.PacketAttribute{
			{Key: "Type", Value: constants.TypeNameNullStr(field.Type)},
			{Key: "Len", Value: field.Len},
		}
		if field.ExtInfo.ExtID != 0 {
			tmpData = append(tmpData, []protocol.PacketAttribute{
				{Key: "ExtTypeName", Value: field.ExtInfo.ExtTypeName},
			}...)
		}
		fieldAttrs = append(fieldAttrs, protocol.PacketAttribute{
			Key:   fmt.Sprintf("%d) Field '%s'", i, field.Name),
			Value: tmpData,
		})
	}
	return r.sqType.String(), []protocol.PacketAttribute{
		{Key: "Direction", Value: r.direction},
		{Key: "Fields", Value: fieldAttrs},
	}
}
