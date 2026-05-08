// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/bidir"
	"gitee.com/GBase8s/go-gbase8s/internal/protocol/cs"
	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

type Rollback struct {
	Conn util.Transport
}

// xact_stat + eof
func (r *Rollback) Handle() error {
	err := NewPipeline(r.Conn).ExecuteSimple(
		cs.NewRbworkMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("rollback_handle", util.KindProtocol, "failed to execute rollback", err)
	}
	return nil
}
