package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

type idMessage struct {
	sqType constants.ProtocolType
	statId uint16
}

func NewIdMsg(statId uint16) *idMessage {
	return &idMessage{
		sqType: constants.SQ_ID,
		statId: statId,
	}
}

func (i *idMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	internal.WriteShort(&buf, uint16(i.sqType))
	internal.WriteShort(&buf, uint16(i.statId))
	return buf.Bytes()
}
