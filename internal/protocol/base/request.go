package base

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type BaseMessage struct {
	SQType constants.ProtocolType
}

func (b *BaseMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(b.SQType)); err != nil {
		return nil, util.Wrap("encode_base_message", util.KindIO,
			"failed to write message type", err, false, map[string]interface{}{
				"sq_type": b.SQType,
			})
	}
	return buf.Bytes(), nil
}

func (b *BaseMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return b.SQType.String(), []protocol.PacketAttribute{}
}
