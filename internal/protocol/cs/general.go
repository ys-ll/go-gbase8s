// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package cs

import (
	"github.com/maktub/go-gbase8s/internal/constants"
	"github.com/maktub/go-gbase8s/internal/protocol/base"
)

type ndescribeMessage struct {
	base.BaseMessage
}

func NewNdescribeMsg() *ndescribeMessage {
	return &ndescribeMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_NDESCRIBE}}
}

type wantdoneMessage struct {
	base.BaseMessage
}

func NewWantdoneMsg() *wantdoneMessage {
	return &wantdoneMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_WANTDONE}}
}

type executeMessage struct {
	base.BaseMessage
}

func NewExecuteMsg() *executeMessage {
	return &executeMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_EXECUTE}}
}

type releaseMessage struct {
	base.BaseMessage
}

func NewReleaseMsg() *releaseMessage {
	return &releaseMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_RELEASE}}
}

type closeMessage struct {
	base.BaseMessage
}

func NewCloseMsg() *closeMessage {
	return &closeMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_CLOSE}}
}

type cidescribeMessage struct {
	base.BaseMessage
}

func NewCidescribeMsg() *cidescribeMessage {
	return &cidescribeMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_CIDESCRIBE}}
}

type openMessage struct {
	base.BaseMessage
}

func NewOpenMsg() *openMessage {
	return &openMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_OPEN}}
}

type beginMessage struct {
	base.BaseMessage
}

func NewBeginMsg() *beginMessage {
	return &beginMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_BEGIN}}
}

type cmmtworkMessage struct {
	base.BaseMessage
}

func NewCmmtworkMsg() *cmmtworkMessage {
	return &cmmtworkMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_CMMTWORK}}
}

type exselectMessage struct {
	base.BaseMessage
}

func NewExselectMsg() *exselectMessage {
	return &exselectMessage{BaseMessage: base.BaseMessage{SQType: constants.SQ_EXSELECT}}
}
