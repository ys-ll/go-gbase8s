package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

type prepareMessage struct {
	sqType  uint16
	bindNum uint16
	sql     string
}

func NewPrepareMsg(bnum uint16, sql string) *prepareMessage {
	return &prepareMessage{
		sqType:  uint16(constants.SQ_PREPARE),
		bindNum: bnum,
		sql:     sql,
	}
}

func (p *prepareMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	util.WriteUShort(&buf, p.sqType)
	util.WriteUShort(&buf, p.bindNum)
	util.WritePad4LenBlkStr(&buf, p.sql)
	return buf.Bytes()
}
