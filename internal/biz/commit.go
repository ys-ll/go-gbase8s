// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Commit struct {
	Executor PipeExecutor
}

func NewCommit(conn util.Transport) *Commit {
	return &Commit{
		Executor: NewPipeline(conn),
	}
}

// xactstat + eof
func (c *Commit) Handle() error {
	err := c.Executor.ExecuteSimple(
		cs.NewCmmtworkMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("commit_handle", util.KindProtocol, "failed to execute commit transaction", err)
	}
	return nil
}
