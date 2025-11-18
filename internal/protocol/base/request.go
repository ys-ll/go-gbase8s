package base

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

type BaseMessage struct {
	SQType constants.ProtocolType
}

func (b *BaseMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	util.WriteUShort(&buf, uint16(b.SQType))
	return buf.Bytes()
}
