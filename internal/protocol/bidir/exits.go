package bidir

import (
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
	return res, nil
}
