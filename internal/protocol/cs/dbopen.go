package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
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
	payload, paylen := internal.PadStrToEvenBytes(d.dbname)
	internal.WriteShort(&buf, uint16(d.sqType))
	internal.WriteShort(&buf, paylen)
	internal.WriteBytes(&buf, payload)
	internal.WriteShort(&buf, 0) // todo  0 EXCLUSIVE todo
	return buf.Bytes()
}
