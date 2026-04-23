// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type Commit struct {
	Conn util.Transport
}

// xactstat + eof
func (c *Commit) Handle() error {
	err := NewPipeline(c.Conn).ExecuteSimple(
		cs.NewCmmtworkMsg(),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("commit_handle", util.KindProtocol, "failed to execute commit transaction", err)
	}
	return nil
}
