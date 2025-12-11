// ret_type.go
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
		return nil, util.Wrap("encode_ret_type", util.KindIO,
			"failed to write message type", err, false, nil)
	}
	if err := util.WriteUShort(&buf, uint16(r.direction)); err != nil {
		return nil, util.Wrap("encode_ret_type", util.KindIO,
			"failed to write direction", err, false, nil)
	}
	if err := util.WriteUShort(&buf, uint16(len(r.data))); err != nil {
		return nil, util.Wrap("encode_ret_type", util.KindIO,
			"failed to write data length", err, false, map[string]interface{}{
				"data_length": len(r.data),
			})
	}

	for i, v := range r.data {
		if err := util.WriteUShort(&buf, uint16(constants.UdtConv(int(v.Type), v.ExtInfo.ExtID))); err != nil {
			return nil, util.Wrap("encode_ret_type", util.KindIO,
				"failed to write field type", err, false, map[string]interface{}{
					"field_index": i,
					"field_type":  v.Type,
				})
		}

		if !constants.IsSimpleType(int(v.Type)) {
			if err := util.WritePadLenBlkStr(&buf, v.ExtInfo.OwnerName); err != nil {
				return nil, util.Wrap("encode_ret_type", util.KindIO,
					"failed to write owner name", err, false, map[string]interface{}{
						"field_index":   i,
						"owner_name":    v.ExtInfo.OwnerName,
						"ext_type_name": v.ExtInfo.ExtTypeName,
					})
			}
			if err := util.WritePadLenBlkStr(&buf, v.ExtInfo.ExtTypeName); err != nil {
				return nil, util.Wrap("encode_ret_type", util.KindIO,
					"failed to write ext type name", err, false, map[string]interface{}{
						"field_index":   i,
						"owner_name":    v.ExtInfo.OwnerName,
						"ext_type_name": v.ExtInfo.ExtTypeName,
					})
			}
		}

		if err := util.WriteUInt(&buf, v.Len); err != nil {
			return nil, util.Wrap("encode_ret_type", util.KindIO,
				"failed to write field length", err, false, map[string]interface{}{
					"field_index": i,
					"field_len":   v.Len,
				})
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
