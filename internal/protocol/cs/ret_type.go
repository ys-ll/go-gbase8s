package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type retTypeMessage struct {
	sqType    constants.ProtocolType
	Direction uint16
}

func NewRetTypeMsg() *retTypeMessage {
	return &retTypeMessage{
		sqType:    constants.SQ_RET_TYPE,
		Direction: 1,
	}
}

func (r *retTypeMessage) EncodeMsg(data []protocol.DescFieldInfo) []byte {
	var buf bytes.Buffer
	internal.WriteShort(&buf, uint16(r.sqType))
	internal.WriteShort(&buf, uint16(r.Direction))
	internal.WriteShort(&buf, uint16(len(data)))
	for _, v := range data {
		internal.WriteShort(&buf, v.Type)
		internal.WriteInt(&buf, v.Len)
	}
	return buf.Bytes()
}
