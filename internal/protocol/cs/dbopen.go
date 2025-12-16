package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/util"
)

const (
	NOTEXCLUSIVE = iota // 非排他 / 共享
	EXCLUSIVE           // 独占
)

type dbOpenMessage struct {
	sqType    constants.ProtocolType
	dbname    string
	exclusive int
}

func NewDBOpenMsg(dbname string) *dbOpenMessage {
	return &dbOpenMessage{
		sqType:    constants.SQ_DBOPEN,
		dbname:    dbname,
		exclusive: NOTEXCLUSIVE, // 是否独占模式打开
	}
}

func (d *dbOpenMessage) EncodeMsg() ([]byte, error) {
	var buf bytes.Buffer
	if err := util.WriteUShort(&buf, uint16(d.sqType)); err != nil {
		return nil, util.Wrap("encode_dbopen", util.KindIO,
			"failed to write message type", err, false, nil)
	}
	if err := util.WritePadLenBlkStr(&buf, d.dbname); err != nil {
		return nil, util.Wrap("encode_dbopen", util.KindIO,
			"failed to write database name", err, false, map[string]interface{}{
				"dbname": d.dbname,
			})
	}
	if err := util.WriteUShort(&buf, uint16(d.exclusive)); err != nil {
		return nil, util.Wrap("encode_dbopen", util.KindIO,
			"failed to write exclusive flag", err, false, nil)
	}
	return buf.Bytes(), nil
}

func (d *dbOpenMessage) PacketAttributes() (string, []protocol.PacketAttribute) {
	return d.sqType.String(), []protocol.PacketAttribute{
		{Key: "DBname", Value: d.dbname},
		{Key: "Exclusive", Value: d.exclusive},
	}
}
