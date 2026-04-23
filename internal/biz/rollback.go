// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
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
