package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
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
	util.WriteUShort(&buf, uint16(i.sqType))
	util.WriteUShort(&buf, uint16(i.stmtId))
	return buf.Bytes()
}
