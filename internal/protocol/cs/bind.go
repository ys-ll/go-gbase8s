package cs

import (
	"bytes"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/parser"
	"github.com/maktub/go-gbase8s/internal/util"
)

type bindMessage struct {
	sqType constants.ProtocolType
	shCnt  uint16
	args   []any
}

func NewBindMsg(args []any) *bindMessage {
	return &bindMessage{
		sqType: constants.SQ_BIND,
		shCnt:  uint16(len(args)),
		args:   args,
	}
}

func (b *bindMessage) EncodeMsg() []byte {
	if len(b.args) == 0 {
		return nil
	}
	var buf bytes.Buffer
	util.WriteUShort(&buf, uint16(b.sqType))
	util.WriteUShort(&buf, uint16(b.shCnt))
	if b.shCnt > 0 {
		b.printvalues(&buf)
	}
	return buf.Bytes()
}

// printvalues
func (b *bindMessage) printvalues(buf *bytes.Buffer) error {
	for i := 0; i < int(b.shCnt); i++ {
		err := parser.InputField(buf, b.args[i])
		if err != nil {
			return err
		}
	}
	return nil
}
