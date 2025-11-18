package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

type rbworkMessage struct {
	sqType    constants.ProtocolType
	savePoint uint16
}

func NewRbworkMsg() *rbworkMessage {
	return &rbworkMessage{
		sqType:    constants.SQ_RBWORK,
		savePoint: 0,
	}
}

func (r *rbworkMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	util.WriteUShort(&buf, uint16(r.sqType))
	util.WriteUShort(&buf, uint16(r.savePoint))
	return buf.Bytes()
}
