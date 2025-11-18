package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/util"
)

const (
	EXCLUSIVE = iota
	NOEXCLUSIVE
)

type dbOpenMessage struct {
	sqType constants.ProtocolType
	dbname string
}

func NewDBOpenMsg(dbname string) *dbOpenMessage {
	return &dbOpenMessage{
		sqType: constants.SQ_DBOPEN,
		dbname: dbname,
	}
}

func (d *dbOpenMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	util.WriteUShort(&buf, uint16(d.sqType))
	util.WritePadLenBlkStr(&buf, d.dbname)
	util.WriteUShort(&buf, EXCLUSIVE) //todo 区别是什么
	return buf.Bytes()
}
