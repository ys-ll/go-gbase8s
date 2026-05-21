// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type DBOpen struct {
	Executor PipeExecutor
}

func NewDBOpen(conn util.Transport) *DBOpen {
	return &DBOpen{
		Executor: NewPipeline(conn),
	}
}

// done + cost + eof
func (d *DBOpen) Handle(dbname string) error {
	err := d.Executor.ExecuteSimple(
		cs.NewDBOpenMsg(dbname),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("dbopen_handle", util.KindProtocol, "failed to execute database open", err)
	}
	return nil
}
