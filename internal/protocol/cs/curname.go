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

func (c *curnameMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(c.sqType)); err != nil {
		return nil, util.Wrap("encode_curname", util.KindIO,
			"failed to write message type", err, false, nil)
	}
	if err := util.WritePadLenBlkStr(&buf, cursorName); err != nil {
		return nil, util.Wrap("encode_curname", util.KindIO,
			"failed to write cursor name", err, false, nil)
	}
	return buf.Bytes(), nil
}
