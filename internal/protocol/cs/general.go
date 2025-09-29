package cs

import (
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
)

type ndescribeMessage struct {
	base.BaseMessage
}

func NewNdescribeMsg() *ndescribeMessage {
	return &ndescribeMessage{
		BaseMessage: base.BaseMessage{SqType: constants.SQ_NDESCRIBE},
	}
}

type wantdoneMessage struct {
	base.BaseMessage
}

func NewWantdoneMsg() *wantdoneMessage {
	return &wantdoneMessage{
		BaseMessage: base.BaseMessage{SqType: constants.SQ_WANTDONE},
	}
}

type executeMessage struct {
	base.BaseMessage
}

func NewExecuteMsg() *executeMessage {
	return &executeMessage{
		BaseMessage: base.BaseMessage{SqType: constants.SQ_EXECUTE},
	}
}

type releaseMessage struct {
	base.BaseMessage
}

func NewReleaseMsg() *releaseMessage {
	return &releaseMessage{
		BaseMessage: base.BaseMessage{SqType: constants.SQ_RELEASE},
	}
}

type cidescribeMessage struct {
	base.BaseMessage
}

func NewCidescribeMsg() *cidescribeMessage {
	return &cidescribeMessage{
		BaseMessage: base.BaseMessage{SqType: constants.SQ_CIDESCRIBE},
	}
}

type openMessage struct {
	base.BaseMessage
}

func NewOpenMsg() *openMessage {
	return &openMessage{
		BaseMessage: base.BaseMessage{SqType: constants.SQ_OPEN},
	}
}
