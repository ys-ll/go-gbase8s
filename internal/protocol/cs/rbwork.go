package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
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

func (r *rbworkMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(r.sqType)); err != nil {
		return nil, util.Wrap("encode_rbwork", util.KindIO,
			"failed to write message type", err, false, nil)
	}
	if err := util.WriteUShort(&buf, uint16(r.savePoint)); err != nil {
		return nil, util.Wrap("encode_rbwork", util.KindIO,
			"failed to write save point", err, false, map[string]interface{}{
				"save_point": r.savePoint,
			})
	}
	return buf.Bytes(), nil
}

func (r *rbworkMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return r.sqType.String(), []protocol.PacketAttribute{
		{Key: "SavePoint", Value: r.savePoint},
	}
}
