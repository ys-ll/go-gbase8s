package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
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
	internal.WriteUShort(&buf, uint16(d.sqType))
	internal.WritePadLenBlkStr(&buf, d.dbname)
	internal.WriteUShort(&buf, EXCLUSIVE) //todo 区别是什么
	return buf.Bytes()
}
