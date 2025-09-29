package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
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
	internal.WriteShort(&buf, uint16(n.sqType))
	internal.WriteInt(&buf, n.BufferSize)
	internal.WriteShort(&buf, 0)
	return buf.Bytes()
}
