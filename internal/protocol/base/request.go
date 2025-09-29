package base

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

type BaseMessage struct {
	SqType constants.ProtocolType
}

func (b *BaseMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	internal.WriteShort(&buf, uint16(b.SqType))
	return buf.Bytes()
}
