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
	return &eof{
		BaseMessage: base.BaseMessage{SqType: constants.SQ_EOT},
	}
}

func (e *eof) DecodeMsg(conn internal.Transport) error {
	eof, err := conn.ReadN(2)
	if err != nil {
		return fmt.Errorf("failed to read eof marker: %w", err)
	}
	if got := binary.BigEndian.Uint16(eof); got != uint16(constants.SQ_EOT) {
		return fmt.Errorf("unexpected eof marker: got %s, expected SQ_EOT", internal.GetSqTypeName(got))
	}
	return nil
}
