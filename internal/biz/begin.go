// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Begin struct {
	Executor PipeExecutor
}

func NewBegin(conn util.Transport) *Begin {
	return &Begin{
		Executor: NewPipeline(conn),
	}
}

// xactstat + eof
func (b *Begin) Handle() error {
	err := b.Executor.ExecuteSimple(
		cs.NewBeginMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("begin_handle", util.KindProtocol, "failed to execute begin transaction", err)
	}
	return nil
}
