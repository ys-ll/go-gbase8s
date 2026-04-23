// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"github.com/maktub/go-gbase8s/internal/protocol/bidir"
	"github.com/maktub/go-gbase8s/internal/protocol/cs"
	"github.com/maktub/go-gbase8s/internal/util"
)

type DBOpen struct {
	Conn util.Transport
}

// done + cost + eof
func (d *DBOpen) Handle(dbname string) error {
	err := NewPipeline(d.Conn).ExecuteSimple(
		cs.NewDBOpenMsg(dbname),
		bidir.NewEof(),
	)
	if err != nil {
		return util.Wrap("dbopen_handle", util.KindProtocol, "failed to execute database open", err)
	}
	return nil
}
