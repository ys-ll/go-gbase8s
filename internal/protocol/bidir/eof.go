package bidir

import (
	"encoding/binary"

	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
	"github.com/maktub/go-gbase8s/internal/util"
)

type eof struct {
	base.BaseMessage
}

func NewEof() *eof {
	return &eof{BaseMessage: base.BaseMessage{SQType: constants.SQ_EOT}}
}

func (e *eof) DecodeMsg(conn util.Transport) (*protocol.NilLogField, error) {
	res := &protocol.NilLogField{Name: constants.SQ_EOT.String()}
	buf, err := conn.ReadN(2)
	if err != nil {
		return res, util.Wrap("decode_eof", util.KindIO,
			"failed to read eof marker", err, false, nil)
	}
	got := binary.BigEndian.Uint16(buf)
	expected := uint16(constants.SQ_EOT)
	if got != expected {
		return res, util.Newf("decode_eof", util.KindProtocol,
			"unexpected eof marker: got %s(%d), expected %s(%d)",
			constants.GetSqTypeName(got), got,
			constants.GetSqTypeName(expected), expected)
	}
	return res, nil
}
