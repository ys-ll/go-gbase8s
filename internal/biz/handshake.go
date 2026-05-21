// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Handshake struct {
	Executor PipeExecutor
}

func NewHandshake(conn util.Transport) *Handshake {
	return &Handshake{
		Executor: NewPipeline(conn),
	}
}

// protocols + eof
func (h *Handshake) Handle() error {
	err := h.Executor.ExecuteSimple(
		bidir.NewProtocols(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("handshake_handle", util.KindProtocol, "failed to execute protocols handshake", err)
	}

	err = h.Executor.ExecuteSimple(
		cs.NewInfoMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("handshake_handle", util.KindProtocol, "failed to execute info handshake", err)
	}
	return nil
}
