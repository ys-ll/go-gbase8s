// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package bidir

import (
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
	return res, nil
}
