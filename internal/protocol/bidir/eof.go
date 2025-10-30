package bidir

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal"
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
)

type eof struct {
	base.BaseMessage
}

func NewEof() *eof {
	return &eof{BaseMessage: base.BaseMessage{SQType: constants.SQ_EOT}}
}

func (e *eof) DecodeMsg(conn internal.Transport) error {
	buf, err := conn.ReadN(2)
	if err != nil {
		return fmt.Errorf("read eof marker: %w", err)
	}
	got := binary.BigEndian.Uint16(buf)
	expected := uint16(constants.SQ_EOT)
	if got != expected {
		return fmt.Errorf("unexpected eof marker: got %s(%d), expected %s(%d)",
			internal.GetSqTypeName(got), got,
			internal.GetSqTypeName(expected), expected)
	}
	return nil
}
