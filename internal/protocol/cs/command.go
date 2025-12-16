package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

type commandMessage struct {
	sqType  constants.ProtocolType
	bindNum uint16
	sql     string
}

func NewCommandMsg(sql string) *commandMessage {
	return &commandMessage{
		sqType:  constants.SQ_COMMAND,
		bindNum: 0,
		sql:     sql,
	}
}

func (c *commandMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(c.sqType)); err != nil {
		return nil, util.Wrap("encode_command", util.KindIO,
			"failed to write message type", err, false, nil)
	}
	if err := util.WriteUShort(&buf, c.bindNum); err != nil {
		return nil, util.Wrap("encode_command", util.KindIO,
			"failed to write bind number", err, false, map[string]interface{}{
				"bind_num": c.bindNum,
			})
	}
	if err := util.WritePad4LenBlkStr(&buf, c.sql); err != nil {
		return nil, util.Wrap("encode_command", util.KindIO,
			"failed to write sql statement", err, false, map[string]interface{}{
				"sql_length": len(c.sql),
				"sql":        c.sql,
			})
	}
	return buf.Bytes(), nil
}

func (c *commandMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return c.sqType.String(), []protocol.PacketAttribute{
		{Key: "BindNum", Value: c.bindNum},
		{Key: "SQL", Value: util.CompressWhitespace(c.sql)},
	}
}
