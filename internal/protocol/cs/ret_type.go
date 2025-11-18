package cs

import (
	"bytes"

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

func (r *retTypeMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	util.WriteUShort(&buf, uint16(r.sqType))
	util.WriteUShort(&buf, uint16(r.direction))
	util.WriteUShort(&buf, uint16(len(r.data)))
	for _, v := range r.data {
		util.WriteUShort(&buf, uint16(constants.UdtConv(int(v.Type), v.ExtInfo.ExtID)))
		if !constants.IsSimpleType(int(v.Type)) {
			util.WritePadLenBlkStr(&buf, v.ExtInfo.OwnerName)
			util.WritePadLenBlkStr(&buf, v.ExtInfo.ExtTypeName)
		}
		util.WriteUInt(&buf, v.Len)
	}
	return buf.Bytes()
}
