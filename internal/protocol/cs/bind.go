package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
)

type bindMessage struct {
	sqType    constants.ProtocolType
	shCnt     uint16
	fieldInfo []protocol.IdescFieldInfo
	args      []any
}

func NewBindMsg(fieldInfo []protocol.IdescFieldInfo, args []any) *bindMessage {
	return &bindMessage{
		sqType:    constants.SQ_BIND,
		shCnt:     uint16(len(args)),
		fieldInfo: fieldInfo,
		args:      args,
	}
}

func (b *bindMessage) EncodeMsg() []byte {
	var buf bytes.Buffer
	internal.WriteShort(&buf, uint16(b.sqType))
	internal.WriteShort(&buf, uint16(b.shCnt))
	if b.shCnt > 0 {
		b.printvalues(&buf)
	}
	return buf.Bytes()
}

// printvalues
func (b *bindMessage) printvalues(buf *bytes.Buffer) error {
	for i := 0; i < int(b.shCnt); i++ {
		internal.WriteShort(buf, b.fieldInfo[i].SqlType)

		internal.WriteShort(buf, uint16(0))
		internal.WriteShort(buf, uint16(0))

		switch b.fieldInfo[i].SqlType {
		// case constants.SQL_VARCHAR:
		case 13:
			internal.WriteShort(buf, uint16(len(b.args[i].(string))))
			internal.WriteStrPadBlk(buf, b.args[i].(string))
		case 14:
			internal.WriteShort(buf, uint16(len(b.args[i].(string))))
			internal.WriteStrCStyle(buf, b.args[i].(string))
		}
	}
	return nil
}
