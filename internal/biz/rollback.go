// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type PipeExecutor interface {
	ExecuteSimple(msgs ...Message) error
	Execute(msgs ...Message) ([]interface{}, error)
}

type Rollback struct {
	Executor PipeExecutor
}

func NewRollback(conn util.Transport) *Rollback {
	return &Rollback{
		Executor: NewPipeline(conn),
	}
}

// xact_stat + eof
func (r *Rollback) Handle() error {
	err := r.Executor.ExecuteSimple(
		cs.NewRbworkMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap(
			"rollback_handle",
			util.KindProtocol,
			"failed to execute rollback",
			err,
		)
	}
	return nil
}
