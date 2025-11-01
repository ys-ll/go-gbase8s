package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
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
	internal.WriteUShort(&buf, uint16(c.sqType))
	internal.WritePadLenBlkStr(&buf, cursorName)
	return buf.Bytes()
}
