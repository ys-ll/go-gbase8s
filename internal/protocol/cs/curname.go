package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

const cursorName = "go_cursor_name_1"

type curnameMessage struct {
	sqType constants.ProtocolType
	statId uint16
}

func NewCurnameMsg() *curnameMessage {
	return &curnameMessage{
		sqType: constants.SQ_CURNAME,
	}
}

func (c *curnameMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	util.WriteUShort(&buf, uint16(c.sqType))
	util.WritePadLenBlkStr(&buf, cursorName)
	return buf.Bytes()
}
