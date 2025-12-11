package bidir

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
	"github.com/maktub/go-gbase8s/internal/util"
)

type exits struct {
	base.BaseMessage
}

func NewExit() *exits {
	return &exits{BaseMessage: base.BaseMessage{SQType: constants.SQ_EXIT}}
}

func (e *exits) DecodeMsg(conn util.Transport) (*protocol.NilLogField, error) {
	res := &protocol.NilLogField{Name: constants.SQ_EXIT.String()}

	buf, err := conn.ReadN(2)
	if err != nil {
		return res, util.Wrap("decode_exit", util.KindIO,
			"failed to read exit marker", err, false, nil)
	}
	got := binary.BigEndian.Uint16(buf)
	expected := uint16(constants.SQ_EXIT)
	if got != expected {
		return res, util.Newf("decode_exit", util.KindProtocol,
			"unexpected exit marker: got %s(%d), expected %s(%d)",
			constants.GetSqTypeName(got), got,
			constants.GetSqTypeName(expected), expected)
	}
	return res, nil
}
