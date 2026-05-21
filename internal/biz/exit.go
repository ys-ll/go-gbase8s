// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Exits struct {
	Executor PipeExecutor
}

func NewExits(conn util.Transport) *Exits {
	return &Exits{
		Executor: NewPipeline(conn),
	}
}

// exit
func (e *Exits) Handle() error {
	err := e.Executor.ExecuteSimple(
		bidir.NewExit(),
	)
	if err != nil {
		return util.Wrap("exit_handle", util.KindProtocol, "failed to execute exit", err)
	}
	return nil
}
