package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

type prepareMessage struct {
	sqType  uint16
	bindNum uint16
	sqlLen  uint32
	sqlByte []byte
}

func NewPrepareMsg(bnum uint16, sql string) *prepareMessage {
	sqlByte, len := internal.PadStrToEvenBytes(sql)
	return &prepareMessage{
		sqType:  uint16(constants.SQ_PREPARE),
		bindNum: bnum,
		sqlByte: sqlByte,
		sqlLen:  uint32(len),
	}
}

func (p *prepareMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	internal.WriteShort(&buf, p.sqType)
	internal.WriteShort(&buf, p.bindNum)
	internal.WriteInt(&buf, p.sqlLen)
	internal.WriteBytes(&buf, p.sqlByte)
	return buf.Bytes()
}
