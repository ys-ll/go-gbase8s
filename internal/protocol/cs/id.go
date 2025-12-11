package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type idMessage struct {
	sqType constants.ProtocolType
	stmtId uint16
}

func NewIdMsg(stmtId uint16) *idMessage {
	return &idMessage{
		sqType: constants.SQ_ID,
		stmtId: stmtId,
	}
}

func (i *idMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(i.sqType)); err != nil {
		return nil, util.Wrap("encode_id", util.KindIO,
			"failed to write message type", err, false, nil)
	}
	if err := util.WriteUShort(&buf, uint16(i.stmtId)); err != nil {
		return nil, util.Wrap("encode_id", util.KindIO,
			"failed to write statement id", err, false, map[string]interface{}{
				"stmt_id": i.stmtId,
			})
	}
	return buf.Bytes(), nil
}

func (i *idMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return i.sqType.String(), []protocol.PacketAttribute{
		{Key: "StmtId", Value: i.stmtId},
	}
}
