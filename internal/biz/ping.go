// Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
// All Rights Reserved.
// See LICENSE for full terms.

package biz

import (
	"encoding/binary"

	"gitee.com/GBase8s/go-gbase8s/internal/util"
)

const pingMsg = " SELECT 1 FROM systables WHERE tabid = 1;"

type QueryHandler interface {
	Handle(sql string) ([][]byte, error)
}

type Ping struct {
	Query QueryHandler
}

func NewPing(conn util.Transport) *Ping {
	return &Ping{
		Query: NewRawQuery(conn),
	}
}

func (p *Ping) Handle() error {
	res, err := p.Query.Handle(pingMsg)
	if err != nil {
		return util.Wrap("ping_handle", util.KindProtocol, "ping write failed", err)
	}

	if len(res) == 1 && int(binary.BigEndian.Uint32(res[0])) == 1 {
		return nil
	}
	return util.New("ping_handle", util.KindTypeMismatch, "ping get data failed")
}
