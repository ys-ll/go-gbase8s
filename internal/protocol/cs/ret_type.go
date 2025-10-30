package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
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
	internal.WriteShort(&buf, uint16(r.sqType))
	internal.WriteShort(&buf, uint16(r.direction))
	internal.WriteShort(&buf, uint16(len(r.data)))
	for _, v := range r.data {
		internal.WriteShort(&buf, v.Type)
		internal.WriteInt(&buf, v.Len)
	}
	return buf.Bytes()
}
