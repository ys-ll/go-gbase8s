package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
)

var cursorName = "go_cursor_name_1"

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
	internal.WriteShort(&buf, uint16(c.sqType))
	internal.WriteShort(&buf, uint16(len(cursorName)))
	internal.WriteStrPadBlk(&buf, cursorName)
	return buf.Bytes()
}
