package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

type prepareMessage struct {
	sqType  uint16
	bindNum uint16
	sql     string
}

func NewPrepareMsg(bnum uint16, sql string) *prepareMessage {
	return &prepareMessage{
		sqType:  uint16(constants.SQ_PREPARE),
		bindNum: bnum,
		sql:     sql,
	}
}

func (p *prepareMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, p.sqType); err != nil {
		return nil, util.Wrap("encode_prepare", util.KindIO,
			"failed to write message type", err, false, nil)
	}
	if err := util.WriteUShort(&buf, p.bindNum); err != nil {
		return nil, util.Wrap("encode_prepare", util.KindIO,
			"failed to write bind number", err, false, map[string]interface{}{
				"bind_num": p.bindNum,
			})
	}
	if err := util.WritePad4LenBlkStr(&buf, p.sql); err != nil {
		return nil, util.Wrap("encode_prepare", util.KindIO,
			"failed to write sql statement", err, false, map[string]interface{}{
				"sql_length": len(p.sql),
				"sql":        p.sql,
			})
	}
	return buf.Bytes(), nil
}
