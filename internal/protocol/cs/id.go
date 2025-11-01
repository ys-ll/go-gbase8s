package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

type idMessage struct {
	sqType constants.ProtocolType
	stmtId uint16
}

func NewIdMsg(stmtId uint16) *idMessage {
	return &idMessage{
		sqType: constants.SQ_ID,
		stmtId: stmtId,
	}
}

func (i *idMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	internal.WriteUShort(&buf, uint16(i.sqType))
	internal.WriteUShort(&buf, uint16(i.stmtId))
	return buf.Bytes()
}
