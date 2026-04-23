// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Close struct {
	Conn util.Transport
}

// eof
func (c *Close) Handle(stmtID uint16) error {
	err := NewPipeline(c.Conn).ExecuteSimple(
		cs.NewIdMsg(stmtID),
		cs.NewCloseMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("close_handle", util.KindProtocol, "failed to execute close statement", err)
	}
	return nil
}
