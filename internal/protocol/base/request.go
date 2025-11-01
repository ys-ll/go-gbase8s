package base

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

type BaseMessage struct {
	SQType constants.ProtocolType
}

func (b *BaseMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	internal.WriteUShort(&buf, uint16(b.SQType))
	return buf.Bytes()
}
