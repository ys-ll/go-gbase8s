// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Close struct {
	Executor PipeExecutor
}

func NewClose(conn util.Transport) *Close {
	return &Close{
		Executor: NewPipeline(conn),
	}
}

// eof
func (c *Close) Handle(stmtID uint16) error {
	err := c.Executor.ExecuteSimple(
		cs.NewIdMsg(stmtID),
		cs.NewCloseMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("close_handle", util.KindProtocol, "failed to execute close statement", err)
	}
	return nil
}
