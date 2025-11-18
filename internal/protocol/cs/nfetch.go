package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

type nfetchMessage struct {
	sqType     constants.ProtocolType
	BufferSize uint32
}

func NewNfetchMsg() *nfetchMessage {
	return &nfetchMessage{
		sqType:     constants.SQ_NFETCH,
		BufferSize: 1024 * 4,
	}
}

func (n *nfetchMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	util.WriteUShort(&buf, uint16(n.sqType))
	util.WriteUInt(&buf, n.BufferSize)
	util.WriteUShort(&buf, 0)
	return buf.Bytes()
}
