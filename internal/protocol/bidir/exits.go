package bidir

import (
	"encoding/binary"
	"fmt"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
	"github.com/maktub/go-gbase8s/internal/util"
)

type exits struct {
	base.BaseMessage
}

func NewExit() *exits {
	return &exits{BaseMessage: base.BaseMessage{SQType: constants.SQ_EXIT}}
}

func (e *exits) DecodeMsg(conn util.Transport) error {
	buf, err := conn.ReadN(2)
	if err != nil {
		return fmt.Errorf("read exit marker: %w", err)
	}
	got := binary.BigEndian.Uint16(buf)
	expected := uint16(constants.SQ_EXIT)
	if got != expected {
		return fmt.Errorf("unexpected exit marker: got %s(%d), expected %s(%d)",
			constants.GetSqTypeName(got), got,
			constants.GetSqTypeName(expected), expected)
	}
	return nil
}
